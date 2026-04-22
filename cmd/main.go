package main

import (
    "context"
    "time"

    "kinotower/internal/core/logger"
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
    pool, err = pgxpool.New(context.Background(), "postgres://postgres:12345@localhost:5432/kinotower")
    if err != nil {
        logger.Error.Println("Ошибка подключения к базе:", err)
        return
    }
    defer pool.Close()

    // Инициализация логгера
    logger.Init()

    // Включаем стандартные Gin‑логи + наш JSON‑логгер
    r := gin.New()
    r.Use(gin.Logger())      // [GIN] логи в терминале
    r.Use(gin.Recovery())    // обработка паник
    r.Use(logger.GinLogger()) // JSON‑логи в файлы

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

    // Dictionaries
    r.GET("/api/v1/countries", getCountries)
    r.GET("/api/v1/categories", getCategories)
    r.GET("/api/v1/genders", getGenders)

    logger.Info.Println("Сервер запущен на порту 8080")
    r.Run(":8080")
}

// ---------------- AUTH ----------------

func signup(c *gin.Context) {
    var u User
    if err := c.BindJSON(&u); err != nil {
        c.JSON(400, gin.H{"error": "Invalid input"})
        return
    }

    hashed, _ := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)

    _, err := pool.Exec(context.Background(),
        "INSERT INTO users (fio, email, password, birthday, gender_id) VALUES ($1,$2,$3,$4,$5)",
        u.Fio, u.Email, string(hashed), u.Birthday, u.GenderID)

    if err != nil {
        logger.Error.Println("Ошибка при регистрации:", err)
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    logger.Info.Println("Пользователь зарегистрирован:", u.Email)
    c.JSON(201, gin.H{"status": "success"})
}

func signin(c *gin.Context) {
    var u User
    if err := c.BindJSON(&u); err != nil {
        c.JSON(400, gin.H{"error": "Invalid input"})
        return
    }

    var hashed string
    err := pool.QueryRow(context.Background(),
        "SELECT password FROM users WHERE email=$1", u.Email).Scan(&hashed)
    if err != nil {
        c.JSON(401, gin.H{"error": "User not found"})
        return
    }

    if bcrypt.CompareHashAndPassword([]byte(hashed), []byte(u.Password)) != nil {
        c.JSON(401, gin.H{"error": "Invalid password"})
        return
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "email": u.Email,
        "exp":   time.Now().Add(time.Hour * 24).Unix(),
    })
    tokenString, _ := token.SignedString(jwtKey)

    logger.Info.Println("Пользователь вошёл:", u.Email)
    c.JSON(200, gin.H{"token": tokenString})
}

// ---------------- FILMS ----------------

func getFilms(c *gin.Context) {
    rows, err := pool.Query(context.Background(),
        "SELECT id, name, year_of_issue, duration, age, link_img FROM films ORDER BY year_of_issue DESC LIMIT 10")
    if err != nil {
        logger.Error.Println("Ошибка при получении фильмов:", err)
        c.JSON(500, gin.H{"error": "DB error"})
        return
    }
    defer rows.Close()

    var films []map[string]interface{}
    for rows.Next() {
        var id, year, duration, age int
        var name, linkImg string
        if err := rows.Scan(&id, &name, &year, &duration, &age, &linkImg); err == nil {
            films = append(films, map[string]interface{}{
                "id":       id,
                "name":     name,
                "year":     year,
                "duration": duration,
                "age":      age,
                "link_img": linkImg,
            })
        }
    }
    logger.Info.Println("Список фильмов отправлен")
    c.JSON(200, gin.H{"films": films})
}

func getFilmByID(c *gin.Context) {
    id := c.Param("id")
    var name, linkImg string
    var year, duration, age int
    err := pool.QueryRow(context.Background(),
        "SELECT name, year_of_issue, duration, age, link_img FROM films WHERE id=$1", id).
        Scan(&name, &year, &duration, &age, &linkImg)

    if err != nil {
        c.JSON(404, gin.H{"error": "Film not found"})
        return
    }
    logger.Info.Println("Фильм найден:", name)
    c.JSON(200, gin.H{
        "id":       id,
        "name":     name,
        "year":     year,
        "duration": duration,
        "age":      age,
        "link_img": linkImg,
    })
}

func getFilmReviews(c *gin.Context) {
    id := c.Param("id")
    rows, err := pool.Query(context.Background(),
        "SELECT user_id, message, created_at FROM reviews WHERE film_id=$1", id)
    if err != nil {
        logger.Error.Println("Ошибка при получении отзывов:", err)
        c.JSON(500, gin.H{"error": "DB error"})
        return
    }
    defer rows.Close()

    var reviews []map[string]interface{}
    for rows.Next() {
        var userID int
        var msg string
        var createdAt time.Time
        if err := rows.Scan(&userID, &msg, &createdAt); err == nil {
            reviews = append(reviews, map[string]interface{}{
                "user_id":    userID,
                "message":    msg,
                "created_at": createdAt,
            })
        }
    }
    logger.Info.Println("Отзывы по фильму отправлены")
    c.JSON(200, gin.H{"reviews": reviews})
}

// ---------------- USERS ----------------

func addReview(c *gin.Context) {
    userID := c.Param("id")
    var review Review
    if err := c.BindJSON(&review); err != nil {
        c.JSON(400, gin.H{"error": "Invalid input"})
        return
    }

    _, err := pool.Exec(context.Background(),
        "INSERT INTO reviews (user_id, film_id, message) VALUES ($1,$2,$3)",
        userID, review.FilmID, review.Message)

    if err != nil {
        logger.Error.Println("Ошибка при добавлении отзыва:", err)
        c.JSON(500, gin.H{"error": "DB error"})
        return
    }
    logger.Info.Println("Отзыв добавлен пользователем:", userID)
    c.JSON(201, gin.H{"status": "review added"})
}

func getRatings(c *gin.Context) {
    userID := c.Param("id")
    rows, err := pool.Query(context.Background(),
        "SELECT film_id, ball, created_at FROM ratings WHERE user_id=$1", userID)
    if err != nil {
        logger.Error.Println("Ошибка при получении рейтингов:", err)
        c.JSON(500, gin.H{"error": "DB error"})
        return
    }
    defer rows.Close()

    var ratings []map[string]interface{}
    for rows.Next() {
        var filmID, ball int
        var createdAt time.Time
        if err := rows.Scan(&filmID, &ball, &createdAt); err == nil {
            ratings = append(ratings, map[string]interface{}{
                "film_id":    filmID,
                "ball":       ball,
                "created_at": createdAt,
            })
        }
    }
    logger.Info.Println("Рейтинги пользователя отправлены:", userID)
    c.JSON(200, gin.H{"ratings": ratings})
}

func addRating(c *gin.Context) {
    userID := c.Param("id")
    var rating Rating
    if err := c.BindJSON(&rating); err != nil {
        c.JSON(400, gin.H{"error": "Invalid input"})
        return
    }

    _, err := pool.Exec(context.Background(),
        "INSERT INTO ratings (user_id, film_id, ball) VALUES ($1,$2,$3)",
        userID, rating.FilmID, rating.Ball)

    if err != nil {
        logger.Error.Println("Ошибка при добавлении рейтинга:", err)
        c.JSON(500, gin.H{"error": "DB error"})
        return
    }
    logger.Info.Println("Рейтинг добавлен пользователем:", userID)
    c.JSON(201, gin.H{"status": "rating added"})
}

// ---------------- DICTIONARIES ----------------

func getCountries(c *gin.Context) {
    rows, err := pool.Query(context.Background(), "SELECT id, name FROM countries")
    if err != nil {
        logger.Error.Println("Ошибка при получении стран:", err)
        c.JSON(500, gin.H{"error": "DB error"})
        return
    }
    defer rows.Close()

    var countries []map[string]interface{}
    for rows.Next() {
        var id int
        var name string
        if err := rows.Scan(&id, &name); err == nil {
            countries = append(countries, map[string]interface{}{
                "id":   id,
                "name": name,
            })
        }
    }
    logger.Info.Println("Список стран отправлен")
    c.JSON(200, gin.H{"countries": countries})
}

func getCategories(c *gin.Context) {
    rows, err := pool.Query(context.Background(),
        "SELECT id, name, parent_id, deleted_at FROM categories")
    if err != nil {
        logger.Error.Println("Ошибка при получении категорий:", err)
        c.JSON(500, gin.H{"error": "DB error"})
        return
    }
    defer rows.Close()

    var categories []map[string]interface{}
    for rows.Next() {
        var id int
        var name string
        var parentID *int
        var deletedAt *time.Time
        if err := rows.Scan(&id, &name, &parentID, &deletedAt); err == nil {
            categories = append(categories, map[string]interface{}{
                "id":         id,
                "name":       name,
                "parent_id":  parentID,
                "deleted_at": deletedAt,
            })
        }
    }
    logger.Info.Println("Список категорий отправлен")
    c.JSON(200, gin.H{"categories": categories})
}

func getGenders(c *gin.Context) {
    rows, err := pool.Query(context.Background(), "SELECT id, name FROM gender")
    if err != nil {
        logger.Error.Println("Ошибка при получении гендеров:", err)
        c.JSON(500, gin.H{"error": "DB error"})
        return
    }
    defer rows.Close()

    var genders []map[string]interface{}
    for rows.Next() {
        var id int
        var name string
        if err := rows.Scan(&id, &name); err == nil {
            genders = append(genders, map[string]interface{}{
                "id":   id,
                "name": name,
            })
        }
    }
    logger.Info.Println("Список гендеров отправлен")
    c.JSON(200, gin.H{"genders": genders})
}