package mem

import (
	"fmt"
	"sync"
)

//internal/repository/mem/

//Этот пакет содержит реализацию работы с базой данных, а также со внешними сервисами.
//Важно, чтобы репозиторий не содержал бизнес-логику.
//Репозиторий реализует паттерн Repository и служит абстракцией над различными источниками данных, такими как:
//- базы данных (PostgreSQL, MySQL и др.)
//- внешние API
//- файловые системы
//- кэши (Redis, Memcached)
//- другие источники данных.

type TStorage struct {
	mu   sync.Mutex
	data map[string]float64 // key + data
}

func NewRepo() *TStorage {
	//const lcOper = "NewRepoDB()"
	//fmt.Printf("\n%s", lcOper)
	return &TStorage{
		data: make(map[string]float64),
	}
}
func (me *TStorage) Init() {
	const lcOper = "TStorage.Init()"
	fmt.Printf("\n%s", lcOper)
}
func (me *TStorage) Close() {
	const lcOper = "TStorage.Close()"
	fmt.Printf("\n%s", lcOper)
}
func (me *TStorage) Read(ivKey string) (evVal float64, evOK bool) {
	const lcOper = "TStorage.Read()"
	fmt.Printf("\n%s", lcOper)
	me.mu.Lock()
	defer me.mu.Unlock()
	evVal, evOK = me.data[ivKey]
	//if evOK != true {		//error!	}
	fmt.Printf("\nevVal=%v", evVal)
	fmt.Printf("\nevOK=%v", evOK)
	return evVal, evOK
}
func (me *TStorage) Upd(ivKey string, ivVal float64) {
	const lcOper = "TStorage.Upd()"
	fmt.Printf("\n%s", lcOper)
	fmt.Printf("\nivVal=%v", ivVal)
	me.mu.Lock()
	me.data[ivKey] = ivVal
	me.mu.Unlock()
}
func (me *TStorage) Ins(ivKey string, ivVal float64) {
	const lcOper = "TStorage.Ins()"
	fmt.Printf("\n%s", lcOper)
	fmt.Printf("\nivVal=%v", ivVal)
	me.mu.Lock()
	me.data[ivKey] = ivVal
	me.mu.Unlock()
}
func (me *TStorage) Del(ivKey string) {
	const lcOper = "TStorage.Del()"
	fmt.Printf("\n%s", lcOper)
	fmt.Printf("\nivKey=%v", ivKey)
	me.mu.Lock()
	delete(me.data, ivKey)
	me.mu.Unlock()
}

/*
type Storage struct {
    mu sync.Mutex
    data map[string][]byte // ключ - строка, значение - байты объекта
}

func (s *Storage) Set(key string, value []byte) {
    s.mu.Lock()
    s.data[key] = value
    s.mu.Unlock()
}

func (s *Storage) Get(key string) ([]byte, bool) {
    s.mu.Lock()
    defer s.mu.Unlock()
    value, exists := s.data[key]
    return value, exists
}

func (s *Storage) Delete(key string) {
    s.mu.Lock()
    delete(s.data, key)
    s.mu.Unlock()
}

Пример использования:
storage := &Storage{data: make(map[string][]byte)}
storage.Set("user:123", []byte("John"))
val, _ := storage.Get("user:123")
*/
