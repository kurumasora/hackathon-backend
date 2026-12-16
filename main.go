package main

import (
	"database/sql"
	"fmt"
	"kaizen/controller"
	"kaizen/dao"
	"kaizen/usecase"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	_ "github.com/go-sql-driver/mysql"
)

func initDB() *sql.DB {

	err := godotenv.Load("./.env")

	if err != nil {
		log.Println(".env not found, using environment variables")
	}

	mysqlUser := os.Getenv("MYSQLUSER")
	mysqlUserPwd := os.Getenv("MYSQLUSERPWD")
	mysqlDatabase := os.Getenv("MYSQLDATABASE")
	mysqlHost := os.Getenv("MYSQLHOST")

	_db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@%s/%s", mysqlUser, mysqlUserPwd, mysqlHost, mysqlDatabase))
	if err != nil {
		log.Fatalf("fail: sql.Open, %v\n", err)
	}

	if err := _db.Ping(); err != nil {
		log.Fatalf("fail: _db.Ping, %v\n", err)
	}
	return _db

}

func main() {
	db := initDB()

	userDao := dao.NewUserDao(db)

	userSearchUsecase := usecase.NewUserSearchUsecase(userDao)

	userRegisterUsecase := usecase.NewUserRegisterUsecase(userDao)

	userSearchController := controller.NewUserSearchController(userSearchUsecase)

	userRegisterController := controller.NewUserRegisterController(userRegisterUsecase)

	//第二引数にhandler関数を渡す
	http.HandleFunc("/user",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {

			//GET
			case http.MethodGet:
				userSearchController.Handle(w, r)

			//POST
			case http.MethodPost:
				userRegisterController.Handle(w, r)

			default:
				log.Printf("fail: HTTP Method is %s\n", r.Method)
				w.WriteHeader(http.StatusBadRequest)
				return

			}
		})

	// Ctrl+CでHTTPサーバー停止時にDBをクローズする
	closeDBWithSysCall(db)

	// 8000番ポートでリクエストを待ち受ける
	log.Println("Listening...")
	if err := http.ListenAndServe(":8001", nil); err != nil {
		log.Fatal(err)
	}

}

// Ctrl+CでHTTPサーバー停止時にDBをクローズする
func closeDBWithSysCall(db *sql.DB) {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		s := <-sig
		log.Printf("received syscall, %v", s)

		if err := db.Close(); err != nil {
			log.Fatal(err)
		}
		log.Printf("success: db.Close()")
		os.Exit(0)
	}()

}
