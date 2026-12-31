package handler

import model "github.com/zlob2k/zumetric/internal/model"

//internal/handler/

type TPostMetrUseCase interface {
	Run(ioUrlPars model.TUrlObj) (string, error)
}
