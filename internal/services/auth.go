package services

import (
	"context"
	"errors"
	"time"

	"cloudinary-app/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
	"github.com/o1egl/paseto"
)

type AuthService struct {
	secretKey string
	paseto    *paseto.V2
}

type TokenClaims struct {
	UserID   string    `json:"user_id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
	IssuedAt time.Time `json:"iat"`
	ExpireAt time.Time `json:"exp"`
}

func NewAuthService(secretKey string) *AuthService {
	return &AuthService{
		secretKey: secretKey,
		paseto:    paseto.NewV2(),
	}
}

func (s *AuthService) HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

func (s *AuthService) CheckPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

func (s *AuthService) GenerateToken(user *models.User) (string, error) {
	now := time.Now()
	claims := TokenClaims{
		UserID:   user.ID.Hex(),
		Username: user.Username,
		Email:    user.Email,
		IssuedAt: now,
		ExpireAt: now.Add(24 * time.Hour), // Token expires in 24 hours
	}

	token, err := s.paseto.Encrypt([]byte(s.secretKey), claims, nil)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *AuthService) ValidateToken(tokenString string) (*TokenClaims, error) {
	var claims TokenClaims
	err := s.paseto.Decrypt(tokenString, []byte(s.secretKey), &claims, nil)
	if err != nil {
		return nil, err
	}

	if time.Now().After(claims.ExpireAt) {
		return nil, errors.New("token has expired")
	}

	return &claims, nil
}

func (s *AuthService) Register(db *mongo.Database, req *models.RegisterRequest) (*models.User, error) {
	collection := db.Collection("users")

	// Check if user already exists
	var existingUser models.User
	err := collection.FindOne(context.Background(), bson.M{"email": req.Email}).Decode(&existingUser)
	if err == nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := s.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Create new user
	user := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  req.Username,
		Email:     req.Email,
		Password:  hashedPassword,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err = collection.InsertOne(context.Background(), user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(db *mongo.Database, req *models.LoginRequest) (*models.User, error) {
	collection := db.Collection("users")

	var user models.User
	err := collection.FindOne(context.Background(), bson.M{"email": req.Email}).Decode(&user)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	err = s.CheckPassword(user.Password, req.Password)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	return &user, nil
}
