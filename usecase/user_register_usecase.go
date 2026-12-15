package usecase

import (
	"context"
	"errors"
	"fmt"
	"kaizen/dao"
	"kaizen/model"
	"unicode/utf8"

	"github.com/oklog/ulid/v2"
)

type UserRegisterUsecase struct {
	userDao dao.UserDao
}

func NewUserRegisterUsecase(ud dao.UserDao) UserRegisterUsecase {
	return UserRegisterUsecase{userDao: ud}
}

var ErrInvalidInput = errors.New("requirements") //ステータスコードの選別のため（400用）

func validateInput(user model.User) error {
	if user.Name == "" || utf8.RuneCountInString(user.Name) > 50 {
		err := fmt.Errorf("name did not meet requirements: %s: %w", user.Name, ErrInvalidInput)
		return err

	} else if user.Age < 20 || user.Age > 80 {
		err := fmt.Errorf("age did not meet requirements: %d: %w", user.Age, ErrInvalidInput)
		return err
	}

	return nil
}

// 入力要件チェックとulidの生成
// Insert()を呼び出し
func (u UserRegisterUsecase) Execute(ctx context.Context, user model.User) (string, error) {

	//input requirement
	err := validateInput(user)
	if err != nil {
		return "", err
	}

	//ulid
	id := ulid.Make().String()

	user.Id = id

	err = u.userDao.Insert(ctx, user)
	if err != nil {
		err = fmt.Errorf("Insert: %w", err)
		return "", err
	}

	return user.Id, nil

}
