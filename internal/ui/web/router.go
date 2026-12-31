package web

// internal/ui/web

import (
	"net/http"

	handler "github.com/zlob2k/zumetric/internal/handler"
)

func NewRouter(ioUsecases *TUseCases) http.Handler {
	//const lcOper = "NewRouter()"
	//fmt.Printf("\n%s", lcOper)

	loMux := http.NewServeMux()

	loPostMetrHlr := handler.NewPostMetrHandler(ioUsecases.PostMetric)
	//loGetLinksIdHlr := handler.NewGetLinksIdHandler(usecases.GetLinksId, dbparam)

	loMux.Handle("/update/", loPostMetrHlr)
	//loMux.Handle("/links/{id}", loGetLinksIdHlr)

	return loMux

}
