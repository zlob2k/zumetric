package service

import (
	"fmt"

	model "github.com/zlob2k/zumetric/internal/model"
)

//internal/service/

type TPostMetrUseCase struct {
	Repo TRepo
}

func NewPostMetrUseCase(ioRepo TRepo) *TPostMetrUseCase {
	//const lcOper = "NewPostMetricUseCase()"
	//fmt.Printf("\n%s", lcOper)
	return &TPostMetrUseCase{Repo: ioRepo}
}

func (me *TPostMetrUseCase) Run(ioURLPars model.TURLObj) (evStr string, eoErr error) {
	//business-logic...

	//const lcOper = "TPostMetrUseCase.Run()"
	//fmt.Printf("\n%s", lcOper)

	//ioURLPars.Operation,  //counter
	//ioURLPars.Name,       //name
	//ioURLPars.Value)      //123

	me.Repo.Init()
	lvSum := me.SaveMetric(ioURLPars.Operation, ioURLPars.Name, ioURLPars.Value)
	evStr = fmt.Sprint(lvSum)
	return evStr, eoErr
}

func (me *TPostMetrUseCase) SaveMetric(ivOper string, ivKey string, ivVal float64) (evSum float64) {
	switch ivOper {
	case model.GCGauge:
		//где-то должна быть проверка на тип float64
		me.Repo.Upd(ivKey, ivVal)
		evSum = ivVal
	case model.GCCounter:
		//где-то должна быть проверка на тип int64
		lvVal := int64(ivVal)
		lvVal2, lvOk2 := me.Repo.Read(ivKey)
		if lvOk2 {                  //lvOk2 == true {
			lvVal3 := int64(lvVal2)
			lvVal3 = lvVal3 + lvVal
			lvVal2 = float64(lvVal3)
			me.Repo.Upd(ivKey, lvVal2)
			evSum = lvVal2
		} else {
			me.Repo.Ins(ivKey, ivVal)
			evSum = ivVal
		}
	}
	return evSum
	//error 01. Потому что имя одинаковое = nam , а типы разные.

}

/*
func (u *PostLinksUseCase) Run(dbparam model.Tdbparam, url_obj model.TUrlObj) (string, error) {
	// 1.Generate new SHORT_CODE
	// 2.Update database with new URL
	// 3.Generate JSON answer
	// 4.Return answer

	const op = "PostLinksUseCase.Run():"
	fmt.Printf("\n%s", op)

	var err_main error
	var url_obj01 model.TNote
	//var err02 error
	//////////////////////////////
	// 1.Generate new SHORT_CODE
	url_obj01.Short_code, err_main = u.note_repo.GetNewCode()
	url_obj01.Url = url_obj.Url
	//url_obj01.Created_at = time.Now()
	//url_obj01.Visits = 0

	fmt.Printf("\nurl_obj01.Short_code=%d", url_obj01.Short_code)
	fmt.Printf("\nurl_obj01.Url=%s", url_obj01.Url)
	//fmt.Printf("\nurl_obj01.Created_at=%s", url_obj01.Created_at)
	//fmt.Printf("\nurl_obj01.Visits=%d", url_obj01.Visits)

	////////////////////////////
	// 2.Update database with new URL
	if err_main == nil {
		err_main = u.note_repo.InsertLink(url_obj01)
		if err_main != nil {
			fmt.Printf("\n%s Error: %s", op, err_main)
		}
	}

	//////////////////////////////
	// 3.Generate JSON answer
	var json_answer_str string
	type answer_type_0108 struct {
		Short_code string `json:"short_code"`
	}
	if err_main == nil {
		answer := answer_type_0108{Short_code: strconv.Itoa(url_obj01.Short_code)}
		json_data, err_main := json.Marshal(answer)
		if err_main == nil {
			json_answer_str = string(json_data)
			fmt.Printf("\n%s JSON_answer: %s", op, json_answer_str)
		}
	}
	return json_answer_str, err_main
}
*/
//func (u *ViewPostUseCase) renderPost(post Post) (RenderedPost, error) {
