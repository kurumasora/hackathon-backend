package controller

import (
	"encoding/json"
	"errors"
	"kaizen/model"
	"kaizen/usecase"
	"log"
	"net/http"
)

type UserReqForHTTPPost struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type UserResForHTTPPost struct {
	Id string `json:"id"`
}

type UserRegisterController struct {
	userRegisterUsecase usecase.UserRegisterUsecase
}

func NewUserRegisterController(uru usecase.UserRegisterUsecase) UserRegisterController {
	return UserRegisterController{userRegisterUsecase: uru}
}

func (c UserRegisterController) Handle(w http.ResponseWriter, r *http.Request) {
	var req UserReqForHTTPPost

	//body -> json ->req
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		log.Printf("fail: json.Decode: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	//UserReqForHTTPPost -> model.User
	user := model.User{Id: "", Name: req.Name, Age: req.Age}

	//引数userの型がmodel.User
	id, err := c.userRegisterUsecase.Execute(r.Context(), user)
	if err != nil {
		log.Printf("fail: c.userRegisterUsecase.Execute: %v\n", err)

		//ステータスコードの見分け（400 or 500）
		if errors.Is(err, usecase.ErrInvalidInput) {
			w.WriteHeader(http.StatusBadRequest)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	//Exexute()から返されたidをUserResForHTTPPostに格納
	//idはstring
	userResForHTTPPost := UserResForHTTPPost{Id: id}

	//string(UserResForHTTPPost) -> json
	bytes, err := json.Marshal(userResForHTTPPost)
	if err != nil {
		log.Printf("fail: json.Marshal: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(bytes)
}
