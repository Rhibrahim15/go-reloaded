package pipeline

import(
	"go-reloaded/transformer"
)

func ApplyTransformation( data string) string {
	data = transformer.ConvertBase(data)
	return data
}