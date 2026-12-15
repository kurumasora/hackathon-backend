package usecase

import (
	"fmt"
	"kaizen/dao"
	"kaizen/model"
)

type UserSearchUsecase struct {
	userDao dao.UserDao
}

func NewUserSearchUsecase(ud dao.UserDao) UserSearchUsecase {
	return UserSearchUsecase{userDao: ud}
}

// SelectByName()を呼び出す
func (u UserSearchUsecase) Execute(name string) ([]model.User, error) {

	users, err := u.userDao.SelectByName(name) //daoから呼び出し
	if err != nil {
		err = fmt.Errorf("SelectByName: %w", err)
		return nil, err
	}

	return users, nil

}
