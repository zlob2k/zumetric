package service

//internal/service/

type TRepo interface {
	Init()
	Close()
	Read(ivKey string) (evVal float64, evOK bool)
	Upd(ivKey string, ivVal float64)
	Ins(ivKey string, ivVal float64)
	Del(ivKey string)
	//ReadLinkByCode(short_code int) (model.TNote, error)
	//UpdateLinkByCode(note_obj model.TNote) error
	//InsertLink(note_obj model.TNote) error
	//GetNewCode() (new_code int, err error)
	//ParseRequestGet02(wr http.ResponseWriter, req *http.Request) (short_code int, err error)
	//GenAnswerGet02(model.TNote) (string, error)
}
