package db_pg

import "fmt"

//internal/repository/db_pg/

//Этот пакет содержит реализацию работы с базой данных, а также со внешними сервисами.
//Важно, чтобы репозиторий не содержал бизнес-логику.
//Репозиторий реализует паттерн Repository и служит абстракцией над различными источниками данных, такими как:
//- базы данных (PostgreSQL, MySQL и др.)
//- внешние API
//- файловые системы
//- кэши (Redis, Memcached)
//- другие источники данных.

type TRepoDB struct {
	//Dbparam model.Tdbparam
	//DBref   *pgx.Conn
}

func NewRepo() *TRepoDB {
	//const lcOper = "NewRepoDB()"
	//fmt.Printf("\n%s", lcOper)
	return &TRepoDB{}
}
func (me *TRepoDB) Init() {
	const lcOper = "TRepoDB.Init()"
	fmt.Printf("\n%s", lcOper)
}
func (me *TRepoDB) Close() {
	const lcOper = "TRepoDB.Close()"
	fmt.Printf("\n%s", lcOper)

	//errDB := me.DBref.Close()
	//if errDB != nil {
	//	log.Printf("error closing DB: %v", errDB)
	//} else {
	//	log.Println("пул соединений с БД закрыт")
	//}
}
