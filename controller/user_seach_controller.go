package controller

import (
	"encoding/json"
	"kaizen/usecase"
	"log"
	"net/http"
)

type UserResForHTTPGet struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type UserSearchController struct {
	userSearchUsecase usecase.UserSearchUsecase
}

func NewUserSearchController(usu usecase.UserSearchUsecase) UserSearchController {
	return UserSearchController{userSearchUsecase: usu}
}

// Exexcute()を呼び出し
func (c UserSearchController) Handle(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		log.Println("fail: name is empty")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	users, err := c.userSearchUsecase.Execute(name) //usecase呼び出し
	if err != nil {
		log.Printf("fail: c.userSearchUsecase.Execute: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	//model.User -> UserResForHTTPGet（json）
	res := make([]UserResForHTTPGet, 0)

	//ヒットしたuserの数だけ表示する
	for _, v := range users {
		userResForHTTPGet := UserResForHTTPGet{Id: v.Id, Name: v.Name, Age: v.Age} //型変換
		res = append(res, userResForHTTPGet)                                       //スライスresに追記
	}

	bytes, err := json.Marshal(res)
	if err != nil {
		log.Printf("fail: json.Marshal: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(bytes)
}
