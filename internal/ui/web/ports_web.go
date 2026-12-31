package web

import "github.com/zlob2k/zumetric/internal/model"

//internal/ui/web/

type TUseCases struct {
	PostMetric TPostMetrUseCase
	//PostLinks  PostLinksUseCase
	//GetLinksId GetLinksIdUseCase
}

type TPostMetrUseCase interface {
	Run(ioURLPars model.TURLObj) (string, error)
}
type TRepo interface {
	Init()
	Close()
	Read(ivKey string) (evVal float64, evOK bool)
	Upd(ivKey string, ivVal float64)
	Ins(ivKey string, ivVal float64)
	Del(ivKey string)
}

/*
	type PostLinksUseCase interface {
		Run(dbparam model.Tdbparam, url_obj model.TUrlObj) (string, error)
	}

	type GetLinksIdUseCase interface {
		Run(dbparam model.Tdbparam, path string) (string, error)
		//Run(dbparam model.Tdbparam, w http.ResponseWriter, r *http.Request) (string, error)
	}
*/
