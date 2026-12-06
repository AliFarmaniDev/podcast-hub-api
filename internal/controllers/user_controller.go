package controllers

import (
	"errors"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"podcast/internal/models"
	"podcast/internal/validator"
)

// JWT tokens identify their issuer and expire after this duration.
const (
	jwtIssuer       = "podcast"
	tokenExpiration = 24 * time.Hour
)

// UserController handles account, login, and authentication requests.
type UserController struct {
	db         *gorm.DB
	jwtSecret  []byte
	jwtEnabled bool
}

// NewUserController creates a controller and validates its signing secret.
func NewUserController(db *gorm.DB, jwtSecret string, jwtEnabled bool) (*UserController, error) {
	if jwtEnabled && len(strings.TrimSpace(jwtSecret)) < 32 {
		return nil, errors.New("JWT_SECRET must be at least 32 characters")
	}

	return &UserController{db: db, jwtSecret: []byte(jwtSecret), jwtEnabled: jwtEnabled}, nil
}

// createUserRequest contains the public registration fields.
type createUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// loginRequest contains the credentials submitted for login.
type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Create registers a new regular user.
func (controller *UserController) Create(c fiber.Ctx) error {
	var request createUserRequest
	if err := c.Bind().Body(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	if err := validator.ValidateCreateUser(request.Name, request.Email, request.Password); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("hash user password: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not create user"})
	}

	user := models.User{
		Name:         request.Name,
		Email:        request.Email,
		PasswordHash: string(passwordHash),
		Role:         models.RoleUser,
	}
	if err := controller.db.Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "email is already registered"})
		}
		log.Printf("create user: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not create user"})
	}

	return c.Status(fiber.StatusCreated).JSON(user)
}

// Login returns a token after valid credentials.
func (controller *UserController) Login(c fiber.Ctx) error {
	if !controller.jwtEnabled {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "JWT authentication is disabled"})
	}

	var request loginRequest
	if err := c.Bind().Body(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	email := strings.ToLower(strings.TrimSpace(request.Email))
	if err := validator.ValidateLoginUser(email, request.Password); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	var user models.User
	if err := controller.db.Where("email = ?", email).First(&user).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("find user for login: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not log in"})
		}
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid email or password"})
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid email or password"})
	}

	expiresAt := time.Now().Add(tokenExpiration)
	claims := jwt.RegisteredClaims{
		Issuer:    jwtIssuer,
		Subject:   strconv.FormatUint(uint64(user.ID), 10),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(controller.jwtSecret)
	if err != nil {
		log.Printf("sign user token: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not log in"})
	}

	return c.JSON(fiber.Map{
		"token":      token,
		"token_type": "Bearer",
		"expires_at": expiresAt,
	})
}

// Authenticate validates the token and loads the user's current role.
func (controller *UserController) Authenticate() fiber.Handler {
	return func(c fiber.Ctx) error {
		if !controller.jwtEnabled {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "JWT authentication is disabled"})
		}

		scheme, tokenString, ok := strings.Cut(c.Get(fiber.HeaderAuthorization), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(tokenString) == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "bearer token is required"})
		}

		claims := new(jwt.RegisteredClaims)
		token, err := jwt.ParseWithClaims(
			strings.TrimSpace(tokenString),
			claims,
			func(token *jwt.Token) (any, error) {
				if token.Method != jwt.SigningMethodHS256 {
					return nil, errors.New("unexpected signing method")
				}
				return controller.jwtSecret, nil
			},
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithIssuer(jwtIssuer),
		)
		if err != nil || token == nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid or expired token"})
		}

		userID, err := strconv.ParseUint(claims.Subject, 10, 64)
		if err != nil || userID == 0 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token"})
		}

		var user models.User
		if err := controller.db.First(&user, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token"})
			}
			log.Printf("load authenticated user: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not authenticate user"})
		}

		c.Locals("userID", user.ID)
		c.Locals("userRole", user.Role)
		return c.Next()
	}
}

// GetAll returns all active users.
func (controller *UserController) GetAll(c fiber.Ctx) error {
	var users []models.User
	if err := controller.db.Find(&users).Error; err != nil {
		log.Printf("list users: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not list users"})
	}
	return c.JSON(users)
}

// GetByID returns one active user.
func (controller *UserController) GetByID(c fiber.Ctx) error {
	userID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || userID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user id"})
	}

	var user models.User
	if err := controller.db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
		}
		log.Printf("get user: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not get user"})
	}
	return c.JSON(user)
}

// DeleteByID soft-deletes one user.
func (controller *UserController) DeleteByID(c fiber.Ctx) error {
	userID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || userID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user id"})
	}

	result := controller.db.Delete(&models.User{}, userID)
	if result.Error != nil {
		log.Printf("delete user: %v", result.Error)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not delete user"})
	}
	if result.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// DeleteAll soft-deletes all active users.
func (controller *UserController) DeleteAll(c fiber.Ctx) error {
	result := controller.db.Where("1 = 1").Delete(&models.User{})
	if result.Error != nil {
		log.Printf("delete all users: %v", result.Error)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not delete users"})
	}
	return c.JSON(fiber.Map{"deleted": result.RowsAffected})
}
