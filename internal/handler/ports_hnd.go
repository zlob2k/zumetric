package handler

import model "github.com/zlob2k/zumetric/internal/model"

//internal/handler/

type TPostMetrUseCase interface {
	Run(ioURLPars model.TURLObj) (evStr string, eoErr error)
}
