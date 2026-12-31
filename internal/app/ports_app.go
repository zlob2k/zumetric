package app

type TRepo interface {
	Init()
	Close()
	Read(ivKey string) (evVal float64, evOK bool)
	Upd(ivKey string, ivVal float64)
	Ins(ivKey string, ivVal float64)
	Del(ivKey string)
}
