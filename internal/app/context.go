package app

//internal/app

import (
	"log"
	"net/http"

	"github.com/zlob2k/zumetric/internal/repository/mem"
	service "github.com/zlob2k/zumetric/internal/service"
	web "github.com/zlob2k/zumetric/internal/ui/web"
)

type TContext struct {
	ServerAddr string
	Repo       TRepo
	//Repo       db_pg.TRepoDB // внутри есть DBParam?
	//Repo       mem.TStorage
}

func NewContext() *TContext {
	//const lcOper = "NewContext()"
	//fmt.Printf("\n%s", lcOper)
	log.Println("Starting...")

	//loRepo := TRepo(db_pg.NewRepo()) //test 2026-12-30  ok
	//loRepo := db_pg.NewRepo() //test 2026-12-30  ok
	loRepo := mem.NewRepo()
	return &TContext{
		ServerAddr: "127.0.0.1:8080",
		Repo:       loRepo,
	}
}
func (me *TContext) WebServer() *web.TServer {
	//const lcOper = "WebServer()"
	//fmt.Printf("\n%s", lcOper)
	//return web.NewServer(c.ServerAddr, c.Router())
	return web.NewServer(me.ServerAddr, me.Router(), me.Repo)
}
func (me *TContext) Router() http.Handler {
	//const lcOper = "Router()"
	//fmt.Printf("\n%s", lcOper)
	//return web.NewRouter(nil)
	return web.NewRouter(me.UseCases())
}
func (me *TContext) UseCases() *web.TUseCases {
	//const lcOper = "UseCases()"
	//fmt.Printf("\n%s", lcOper)
	//Repository := c.Repos()
	return &web.TUseCases{
		PostMetric: me.PostMetrUseCase(me.Repo),
		//PostLinks:  me.PostLinksUseCase(Repository),
		//GetLinksId: me.GetLinksIdUseCase(Repository),
	}
}
func (me *TContext) PostMetrUseCase(
	//ioRepos *mem.TStorage,
	//ioRepos *db_pg.TRepoDB,
	ioRepos TRepo,
) *service.TPostMetrUseCase {
	return service.NewPostMetrUseCase(ioRepos)
}

//	func (me *Context) GetLinksIdUseCase(repos *database.NoteRepo) *blog.GetLinksIdUseCase {
//		return blog.NewGetLinksIdUseCase(repos)
//	}
//func (me *TContext) Repos() *db_pg.TRepoDB {
//	return db_pg.NewRepo()
//}
