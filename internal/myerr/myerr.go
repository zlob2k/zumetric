package myerr

type TErr struct {
	Text string
	Code int
}

func NewErr(text string, code int) TErr {
	return TErr{
		Text: text,
		Code: code,
	}
}

/*
err := fmt.Errorf("mytxt: %s", "invalid JSON")
http.Error(w, err.Error(), http.StatusBadRequest)
return
*/
