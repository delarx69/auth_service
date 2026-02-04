package postgres

import (
	"auth_service/db"
	"auth_service/internal/dto"
	"auth_service/internal/model"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(pg *db.PostgresRepo) *UserRepo {
	return &UserRepo{
		db: pg.DB,
	}
}

func (r *UserRepo) CreateUserTx(ctx context.Context, user *model.UserEntity) error {
	fmt.Printf("DB: %+v\n", r.db)
	if err := r.db.Ping(); err != nil {
		fmt.Println("Ошибка подключения к базе:", err)
	} else {
		fmt.Println("Подключение к базе успешно\n\n\n\n")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var userID int
	err = tx.QueryRowContext(ctx,
		`INSERT INTO users(login, password, email) 
		 VALUES($1, $2, $3)
		 RETURNING uid`,
		user.Login, user.Password, user.Email,
	).Scan(&userID)
	log.Println(err)
	log.Println(userID)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO userInfo(uid, username, age, firstname, secondname, lastname) 
		 VALUES($1, $2, $3, $4, $5, $6)`,
		userID, user.Username, user.Age, user.FirstName, user.SecondName, user.LastName,
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *UserRepo) LoginUser(ctx context.Context, user *dto.LoginInPut) (string, error) {
	var hashPass string
	err := r.db.QueryRow("SELECT password FROM users WHERE login = $1", user.Login).Scan(&hashPass)
	if err != nil {
		return "", errors.New("user not found")
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashPass), []byte(user.Password))
	if err != nil {
		return "", errors.New("invalid password")
	}

	// Логин успешен
	log.Println("User logged in successfully:", user.Login)
	return "", nil
}
