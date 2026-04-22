package main

import (
    "context"
    "log"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v4"
    "golang.org/x/crypto/bcrypt"
    "github.com/jackc/pgx/v5/pgxpool"
)

var pool *pgxpool.Pool
var jwtKey = []byte("secret")

type User struct {
    ID       int    `json:"id"`
    Fio      string `json:"fio"`
    Email    string `json:"email"`
    Password string `json:"password"`
    Birthday string `json:"birthday"`
    GenderID int    `json:"gender_id"`
}

type Review struct {
    FilmID  int    `json:"film_id"`
    Message string `json:"message"`
}

type Rating struct {
    FilmID int `json:"film_id"`
    Ball   int `json:"ball"`
}

func main() {
    var err error
    pool, err = pgxpool.New(context.Background(), "postgres://postgres:1234@localhost:5432/kinotower")
    if err != nil {
        log.Fatal("Ошибка подключения к базе:", err)
    }
    defer pool.Close()

    r := gin.Default()

    // Auth
    r.POST("/api/v1/auth/signup", signup)
    r.POST("/api/v1/auth/signin", signin)

    // Films
    r.GET("/api/v1/films", getFilms)
    r.GET("/api/v1/films/:id", getFilmByID)
    r.GET("/api/v1/films/:id/reviews", getFilmReviews)

    // Users
    r.POST("/api/v1/users/:id/reviews", addReview)
    r.GET("/api/v1/users/:id/ratings", getRatings)
    r.POST("/api/v1/users/:id/ratings", addRating)

    log.Println("Сервер запущен на порту 8080")
    r.Run(":8080")
}

func signup(c *gin.Context) {
    var u User
    if err := c.BindJSON(&u); err != nil {
        log.Println("Ошибка парсинга JSON:", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
        return
    }

    hashed, _ := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)

    _, err := pool.Exec(context.Background(),
        "INSERT INTO users (fio, email, password, birthday, gender_id) VALUES ($1,$2,$3,$4,$5)",
        u.Fio, u.Email, string(hashed), u.Birthday, u.GenderID)

    if err != nil {
        log.Println("Ошибка вставки в базу:", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    log.Printf("Новый пользователь зарегистрирован: %s (%s)", u.Fio, u.Email)
    c.JSON(http.StatusCreated, gin.H{"status": "success"})
}

func signin(c *gin.Context) {
    var u User
    if err := c.BindJSON(&u); err != nil {
        log.Println("Ошибка парсинга JSON:", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
        return
    }

    var hashed string
    err := pool.QueryRow(context.Background(),
        "SELECT password FROM users WHERE email=$1", u.Email).Scan(&hashed)
    if err != nil {
        log.Println("Ошибка поиска пользователя:", err)
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
        return
    }

    if bcrypt.CompareHashAndPassword([]byte(hashed), []byte(u.Password)) != nil {
        log.Println("Ошибка: неверный пароль для", u.Email)
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid password"})
        return
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "email": u.Email,
        "exp":   time.Now().Add(time.Hour * 24).Unix(),
    })
    tokenString, _ := token.SignedString(jwtKey)

    log.Printf("Пользователь вошёл: %s", u.Email)
    c.JSON(http.StatusOK, gin.H{"token": tokenString})
}

func getFilms(c *gin.Context) {
    log.Println("Запрос списка фильмов")
    c.JSON(http.StatusOK, gin.H{"films": []string{"Film1", "Film2"}})
}

func getFilmByID(c *gin.Context) {
    id := c.Param("id")
    log.Printf("Запрос фильма по ID: %s", id)
    c.JSON(http.StatusOK, gin.H{"film": id})
}

func getFilmReviews(c *gin.Context) {
    id := c.Param("id")
    log.Printf("Запрос отзывов для фильма %s", id)
    c.JSON(http.StatusOK, gin.H{"reviews": []string{"Отзыв1", "Отзыв2"}})
}

func addReview(c *gin.Context) {
    userID := c.Param("id")
    var review Review
    if err := c.BindJSON(&review); err != nil {
        log.Println("Ошибка парсинга отзыва:", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
        return
    }
    log.Printf("Пользователь %s добавил отзыв к фильму %d: %s", userID, review.FilmID, review.Message)
    c.JSON(http.StatusCreated, gin.H{"status": "review added"})
}

func getRatings(c *gin.Context) {
    userID := c.Param("id")
    log.Printf("Запрос оценок пользователя %s", userID)
    c.JSON(http.StatusOK, gin.H{"ratings": []int{5, 4}})
}

func addRating(c *gin.Context) {
    userID := c.Param("id")
    var rating Rating
    if err := c.BindJSON(&rating); err != nil {
        log.Println("Ошибка парсинга оценки:", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
        return
    }
    log.Printf("Пользователь %s поставил оценку %d фильму %d", userID, rating.Ball, rating.FilmID)
    c.JSON(http.StatusCreated, gin.H{"status": "rating added"})
}
