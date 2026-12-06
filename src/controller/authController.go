package controller

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"mux-mongo-api/src/configs"
	"mux-mongo-api/src/helper"
	"mux-mongo-api/src/middleware"
	"mux-mongo-api/src/model"

	"github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func users() *mongo.Collection {
	return configs.GetCollection("users")
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var newUser model.User
	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		middleware.HandleBadRequest(w, "invalid request body")
		return
	}

	if newUser.Email == "" || newUser.Password == "" {
		middleware.HandleBadRequest(w, "email and password are required")
		return
	}

	if !helper.IsValidEmail(newUser.Email) {
		middleware.HandleBadRequest(w, "invalid email format")
		return
	}

	existing, err := getUserByEmail(ctx, newUser.Email)
	if err != nil {
		middleware.HandleServerError(w, "could not look up the user")
		return
	}
	if existing != nil {
		middleware.HandleBadRequest(w, "user with this email already exists")
		return
	}

	hashed, err := HashPassword(newUser.Password)
	if err != nil {
		log.Printf("hashing failed: %v", err)
		middleware.HandleServerError(w, "something went wrong")
		return
	}

	created := model.NewUser(newUser.Email, hashed)

	result, err := users().InsertOne(ctx, created)
	if err != nil {
		log.Printf("insert failed: %v", err)
		middleware.HandleServerError(w, "could not create the user")
		return
	}

	middleware.WriteJSON(w, model.NewSuccessResponse(map[string]interface{}{"id": result.InsertedID}), http.StatusCreated)
}

func LoginUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var credentials model.Login
	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		middleware.HandleBadRequest(w, "invalid request body")
		return
	}

	if credentials.Email == "" || credentials.Password == "" {
		middleware.HandleBadRequest(w, "email and password are required")
		return
	}

	existing, err := getUserByEmail(ctx, credentials.Email)
	if err != nil {
		middleware.HandleServerError(w, "could not look up the user")
		return
	}

	// The same answer for an unknown email and a wrong password, so the endpoint
	// does not tell a caller which addresses are registered.
	if existing == nil || !CheckPasswordHash(credentials.Password, existing.Password) {
		middleware.HandleUnauthorized(w, "invalid email or password")
		return
	}

	token, err := generateJWT(existing.Id.Hex())
	if err != nil {
		log.Printf("token signing failed: %v", err)
		middleware.HandleServerError(w, "could not issue a token")
		return
	}

	middleware.WriteJSON(w, model.NewSuccessResponse(map[string]string{"token": token}), http.StatusOK)
}

// CurrentUser returns the caller behind a valid token.
func CurrentUser(w http.ResponseWriter, r *http.Request) {
	info, ok := middleware.UserFrom(r.Context())
	if !ok {
		middleware.HandleUnauthorized(w, "authentication required")
		return
	}

	user, err := getUserByID(r.Context(), info.ID)
	if err != nil {
		middleware.HandleServerError(w, "could not load the user")
		return
	}
	if user == nil {
		middleware.HandleUnauthorized(w, "the token points at a user that no longer exists")
		return
	}

	middleware.WriteJSON(w, model.NewSuccessResponse(user), http.StatusOK)
}

func getUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := users().FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func getUserByID(ctx context.Context, id string) (*model.User, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, nil
	}

	var user model.User
	err = users().FindOne(ctx, bson.M{"_id": objectID}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func generateJWT(userID string) (string, error) {
	claims := jwt.MapClaims{
		"id":  userID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(configs.EnvPrivateKey()))
}
