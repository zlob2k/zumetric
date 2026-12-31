package web

// internal/ui/web

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

type TServer struct {
	ServerAddr string
	Router     http.Handler
	Repo       TRepo
	//Repo       db_pg.TRepoDB
	//Repo       mem.TStorage
}

// func NewServer(ivServerAddr string, ioRouter http.Handler, ioRepo mem.TStorage) *TServer {
// func NewServer(ivServerAddr string, ioRouter http.Handler, ioRepo db_pg.TRepoDB) *TServer {
func NewServer(ivServerAddr string, ioRouter http.Handler, ioRepo TRepo) *TServer {
	//const lcOper = "NewServer()"
	//fmt.Printf("\n%s", lcOper)
	return &TServer{
		ServerAddr: ivServerAddr,
		Router:     ioRouter,
		Repo:       ioRepo,
	}
}

func (me *TServer) Start() {

	fmt.Printf("Start() ServerAddr = %s", me.ServerAddr)

	loHTTPSrv := &http.Server{
		Addr:              me.ServerAddr,
		Handler:           me.Router,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		errListen := loHTTPSrv.ListenAndServe()
		if errListen != nil && errListen != http.ErrServerClosed {
			fmt.Printf("\nServer error: %v", errListen)
		}
	}()
	// Перехват сигналов. Signal interception.
	// Используем context.Background() - Контекст отмены должен быть независимым от контекста запроса
	loCtxNotify, fCancelNotify := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer fCancelNotify()

	<-loCtxNotify.Done()
	me.Stop(loHTTPSrv)
}

func (me *TServer) Stop(ioHttpSrv *http.Server) {
	//const lcOper = "TServer.Stop()"
	//fmt.Printf("\n%s", lcOper)

	fmt.Printf("\nStop signal received, prepare graceful shutdown %v", "")

	// Graceful shutdown of HTTP-server with timeout.
	// Таймаут на Shutdown обязателен: иначе сервис может висеть бесконечно,
	// если есть «вечные» соединения (например, WebSocket, long polling).
	// Используем context.Background() - Контекст отмены должен быть независимым от контекста запроса
	loCtxShut, fCancelShut := context.WithTimeout(context.Background(), 5*time.Second)
	defer fCancelShut()

	errShut := ioHttpSrv.Shutdown(loCtxShut)
	if errShut != nil {
		fmt.Printf("\nShutdown failed: %v", errShut)
		// можно вернуть err для обработки на уровне сервиса
	} else {
		fmt.Printf("\nHTTP-server stopped %v", "")
	}

	// Закрытие БД после остановки сервера
	me.Repo.Close()
}
