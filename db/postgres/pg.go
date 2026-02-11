package postgres

import (
	"auth_service/db"
	"auth_service/internal/model"
	"context"
	"database/sql"
	"errors"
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

func (r *UserRepo) FindByLogin(ctx context.Context, login string) (string, error) {
	var hashPass string
	err := r.db.QueryRowContext(ctx, "SELECT password FROM users WHERE login = $1", login).Scan(&hashPass)
	if err != nil {
		return "", errors.New("user not found")
	}
	return hashPass, nil
}
