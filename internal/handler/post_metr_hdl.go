package handler

// internal/handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	model "github.com/zlob2k/zumetric/internal/model"
	myerr "github.com/zlob2k/zumetric/internal/myerr"
)

type TPostMetrHandler struct {
	Usecase TPostMetrUseCase
}

func NewPostMetrHandler(ioUsecase TPostMetrUseCase) *TPostMetrHandler {
	//const lcOper = "NewPostMetricHandler()"
	//fmt.Printf("\n%s", lcOper)
	return &TPostMetrHandler{
		Usecase: ioUsecase,
	}
}
func (me *TPostMetrHandler) ServeHTTP(ioWR http.ResponseWriter, ioReq *http.Request) {
	// 1.Parse Request
	// 2.Business logic
	// 3.Send answer

	//const lcOper = "TPostMetrHandler.ServeHTTP()"
	//fmt.Printf("\n%s", lcOper)

	/////////////////////////////////
	// 1.Parse Request
	var loErr myerr.TErr
	var loUrlPars model.TUrlObj
	loUrlPars, loErr = ParseRequest01(ioWR, ioReq)
	if loErr.Code != 0 {
		//loErr100 := fmt.Errorf("%v %s", errPars.Code, errPars.Text)
		loErr100 := fmt.Errorf("%s", loErr.Text)
		http.Error(ioWR, loErr100.Error(), loErr.Code)
		//return
	} else {
		fmt.Printf("\n Oper=%s Name=%s Val=%v",
			loUrlPars.Operation,
			loUrlPars.Name,
			loUrlPars.Value)
	}

	/////////////////////////////////
	// 2.Business-logic
	if loErr.Code == 0 {
		lvSumStr, err := me.Usecase.Run(loUrlPars)
		if err != nil {
			loErr.Code = http.StatusInternalServerError
			loErr.Text = "b logic error"
			loErr100 := fmt.Errorf("%s", loErr.Text)
			http.Error(ioWR, loErr100.Error(), loErr.Code)
		} else {
			ioWR.Write([]byte("Sum=" + lvSumStr + "\n"))
		}
	}

	/////////////////////////////////
	// 3.Send answer
	if loErr.Code == 0 {
		ioWR.Write([]byte("Done!\n"))
	}
}

func ParseRequest01(
	ioWR http.ResponseWriter,
	ioReq *http.Request,
) (
	eoUrl model.TUrlObj,
	eoErr2 myerr.TErr,
) {
	const lcOper = "ParseRequest01()"
	//fmt.Printf("\n%s", lcOper)
	switch ioReq.Method {
	case http.MethodGet:
		// Обработка GET-запроса
		//fmt.Fprintf(wr, "\n%s GET-запрос\n", lcOper) //to browser side
		fmt.Printf("\n\n%s GET-запрос", lcOper) // on server side
		eoErr2 = myerr.NewErr("GET not supported", http.StatusNotImplemented)
		//http.StatusBadRequest 400
		//http.StatusInternalServerError 500
		//http.StatusNotImplemented 501

	case http.MethodPost:
		// Обработка POST-запроса
		//fmt.Fprintf(wr, "\n%s POST-запрос\n", lcOper) //to browser side
		fmt.Printf("\n\n%s POST-запрос", lcOper) // on server side

		//curl -i -X POST http://127.0.0.1:8080/update/gauge/nam/1.34 -H "Content-Type: text/plain"
		//curl -L -i -X POST http://127.0.0.1:8080/update/gauge/nam/1.34 -H "Content-Type: text/plain"

		// Получаем путь и разбиваем по слэшам
		//PATH=/update/gauge/name/1.23   LEN=5
		//fmt.Printf("\n PATH=%v", ioReq.URL.Path)
		lsPathParts := strings.Split(ioReq.URL.Path, "/")

		//CHECKS
		if eoErr2.Code == 0 {
			eoErr2 = CheckPath01(lsPathParts)
			if eoErr2.Code == 0 {
				//Заполнить вых структуру
				//eoUrl.Upd = lsPathParts[1] // update
				eoUrl.Operation = lsPathParts[2] //counter
				eoUrl.Name = lsPathParts[3]      //123
				eoUrl.Value, _ = strconv.ParseFloat(lsPathParts[4], 64)
			} else {
				// Error.Clear result
				eoUrl = (model.TUrlObj{})
			}
		}

		// Проверить Заголовок
		// Content-Type: text/plain
		if eoErr2.Code == 0 {
			eoErr2 = CheckHeader01(ioReq)
			if eoErr2.Code != 0 {
				// Error.Clear result
				eoUrl = (model.TUrlObj{})
			}
		}
	}
	return eoUrl, eoErr2
}
func CheckHeader01(ioReq *http.Request) (eoErr2 myerr.TErr) {
	lvContTyp := ioReq.Header.Get("Content-Type")
	if !strings.Contains(lvContTyp, "text/plain") {
		eoErr2 = myerr.NewErr("Invalid header (Content-Type)", http.StatusBadRequest)
		return eoErr2
	}
	return eoErr2
}
func CheckPath01(isPathParts []string) (eoErr2 myerr.TErr) {
	//fmt.Printf("\nLen=%v", len(isPathParts))
	//if len(isPathParts) > 0 {
	//	fmt.Printf("\nPart0=%s", isPathParts[0])
	//}
	//if len(isPathParts) > 1 {
	//	fmt.Printf("\nPart1=%s", isPathParts[1])
	//}
	//if len(isPathParts) > 2 {
	//	fmt.Printf("\nPart2=%s", isPathParts[2])
	//}
	//if len(isPathParts) > 3 {
	//	fmt.Printf("\nPart3=%s", isPathParts[3])
	//}
	//if len(isPathParts) > 4 {
	//	fmt.Printf("\nPart4=%s", isPathParts[4])
	//}

	//!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!
	//curl -i -X POST http://127.0.0.1:8080/update/gauge//123
	//307 Temporary Redirect
	//При отправке запроса на адрес http://127.0.0.1:8080/update/gauge//123
	//сервер на Go дает ошибку 307 Temporary Redirect.
	//Как поймать ошибку в коде Go на сервере?
	//!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!

	// Запрос без имени метрики - возвращать http.StatusNotFound.
	//Example:
	//POST http://127.0.0.1:8080/update/gauge//123
	//PATH=/update/gauge/123   LEN=4
	if len(isPathParts) < 5 &&
		isPathParts[1] == "update" &&
		(isPathParts[2] == model.GCCounter || isPathParts[2] == model.GCGauge) {
		eoErr2 = myerr.NewErr("Invalid path (empty name)", http.StatusNotFound)
		return eoErr2
	}
	// Проверяем, что структура пути корректна
	if len(isPathParts) != 5 ||
		isPathParts[1] != "update" ||
		(isPathParts[2] != model.GCCounter && isPathParts[2] != model.GCGauge) {
		eoErr2 = myerr.NewErr("Invalid path (path)", http.StatusBadRequest)
		return eoErr2
	}
	// Проверяем, что не пустые  ???так не работает???
	if isPathParts[1] == "" ||
		isPathParts[2] == "" ||
		isPathParts[3] == "" ||
		isPathParts[4] == "" {
		eoErr2 = myerr.NewErr("Invalid path (empty)", http.StatusBadRequest)
		return eoErr2
	}

	//Проверяем counter & integer. (?Перенести в бизнес логику?)
	if isPathParts[2] == model.GCCounter && strings.Contains(isPathParts[4], ".") {
		eoErr2 = myerr.NewErr("Invalid value type", http.StatusBadRequest)
		return eoErr2
	}
	//Проверяем числовое значение. (?Перенести в бизнес логику?)
	var loErrFl64 error
	_, loErrFl64 = strconv.ParseFloat(isPathParts[4], 64)
	if loErrFl64 != nil {
		eoErr2 = myerr.NewErr("Invalid value", http.StatusBadRequest)
		return eoErr2
	}
	return eoErr2
}

/*
func (h *PostLinksHandler) ServeHTTP(wr http.ResponseWriter, req *http.Request) {
	// 0.Parse POST-Request
	// 1.Generate new SHORT_CODE
	// 2.Update database with new URL
	// 3.Generate JSON answer
	// 4.Return answer

	const op = "PostLinksHandler.ServeHTTP():"
	fmt.Printf("\n%s", op)

	/////////////////////////////////
	// 0.Parse POST-Request
	url_obj, err_0210 := ParseRequestPost01(wr, req)
	if err_0210 != nil {
		fmt.Printf("\n%s Error:%s", op, err_0210)
	} else {
		fmt.Printf("\n%s Url:%s", op, url_obj.Url)
	}

	/////////////////////////////////
	// 1.Generate new SHORT_CODE
	// 2.Update database with new URL
	// 3.Generate JSON answer
	// 4.Return answer
	answer, err := h.Usecase.Run(h.Dbparam, url_obj)
	//example answer = {"short_code": "abc123"}

	/////////////////////////////////
	// 5.Send answer
	switch err {
	case nil:
		wr.WriteHeader(http.StatusOK)
		fmt.Fprintf(wr, "%s", answer) //to browser side
		//	SendAnswerHTTP(answer, w)
	default:
		wr.WriteHeader(http.StatusInternalServerError)
		// SendAnswer(err, w)
	}
}

func ParseRequestPost01(wr http.ResponseWriter, req *http.Request) (url model.TUrlObj, err error) {
	const op = "ParseRequestPost01():"
	fmt.Printf("\n%s", op)

	if req.Method == http.MethodPost {
		// Обработка POST-запроса
		//fmt.Fprintf(wr, "\n%s POST-запрос", op) //to browser side
		//fmt.Printf("\n%s POST-запрос", op)      // on server side
		if req.Body != nil {
			// Тело запроса есть, значит, это POST
			body05, err05 := io.ReadAll(req.Body)
			if err05 != nil {
				//fmt.Fprintf(wr, "\nPOST.Body reading error: %v", err05)
				err = err05
			} else {
				BodyStr05 := string(body05)

				// Здесь можно распарсить данные из тела
				reader05 := strings.NewReader(BodyStr05)
				json_decoder05 := json.NewDecoder(reader05)
				err051 := json_decoder05.Decode(&url)
				if err051 != nil {
					//fmt.Fprintf(wr, "\nError in json_decoder05.Decode: %v", err051)
					err = err051
				}
			}
		}
	} else if req.Method == http.MethodGet {
		// Обработка GET-запроса  http://127.0.0.1:443/links/29
		//fmt.Fprintf(wr, "\n%s GET-запрос", op) //to browser side
		//fmt.Printf("\n%s GET-запрос", op)      // on server side
	}
	return url, err
}
*/
