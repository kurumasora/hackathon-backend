package dao

import (
	"context"
	"database/sql"
	"fmt"
	"kaizen/model"
)

type UserDao struct { //関数に格納するための構造体
	db *sql.DB
}

func NewUserDao(conn *sql.DB) UserDao { //構造体からインスタンスを作成
	return UserDao{db: conn}
}

func (d UserDao) SelectByName(name string) ([]model.User, error) { //select

	//行を返すSQL文を実行
	rows, err := d.db.Query("SELECT id, name, age FROM user WHERE name = ?", name)
	if err != nil {
		err = fmt.Errorf("db.Query: %w", err)
		return nil, err
	}
	defer rows.Close()

	//結果を格納するスライスを作成
	users := make([]model.User, 0)

	//rowsの次の行に進む
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.Id, &u.Name, &u.Age); err != nil {
			err = fmt.Errorf("rows.Scan: %w", err)
			return nil, err
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		err = fmt.Errorf("rows.Err: %w", err)
		return nil, err
	}

	return users, nil
}

func (d UserDao) Insert(ctx context.Context, user model.User) error { //insert
	tx, err := d.db.BeginTx(ctx, nil) //transaction
	if err != nil {
		err = fmt.Errorf("db.BeginTx: %w", err)
		return err
	}

	defer tx.Rollback()

	//行を返さないSQLを実行
	_, err = tx.ExecContext(ctx, "insert into user (id, name, age) values (?, ?, ?)", user.Id, user.Name, user.Age)
	if err != nil {
		err = fmt.Errorf("tx.ExecContext: %w", err)
		return err
	}

	if err := tx.Commit(); err != nil { // 確定
		err = fmt.Errorf("tx.Commit: %w", err)
		return err
	}
	return nil
}
