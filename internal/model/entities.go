package model

//internal/model/

//Name conventions:
//C - constant  (LC,GC)
//T - type
//V - value     (lv local,GV global)
//S - structure,slice,map (ls local, GS global)
//F - function
//O - object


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
// NOTE: Не усложняем пример, вводя иерархическую вложенность структур.
// Органичиваясь плоской моделью.
// Delta и Value объявлены через указатели,
// что бы отличать значение "0", от не заданного значения
// и соответственно не кодировать в структуру.
/*
type Metrics struct {
	ID    string   `json:"id"`
	MType string   `json:"type"`
	Delta *int64   `json:"delta,omitempty"`
	Value *float64 `json:"value,omitempty"`
	Hash  string   `json:"hash,omitempty"`
}
*/