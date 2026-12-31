package model

//internal/model/

//Name conventions:
//C - constant  (LC,GC)
//T - type
//V - value     (lv local,GV global)
//S - structure,slice (ls local, GS global)
//M - map
//F - function
//O - object
//err

const (
	GCCounter = "counter"
	GCGauge   = "gauge"
)

type TMemStorage struct {
	Name  string
	Value float64
}
type TUrlObj struct {
	Operation string //overwrite, add
	Name      string
	Value     float64
}
