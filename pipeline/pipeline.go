package pipeline

import (
	"go-reloaded/transformer"
)

func ApplyTransformation(data string) string {
	data = transformer.ConvertBase(data)
	data = transformer.TransformCase(data)
	data = transformer.FixArticles(data)
	data = transformer.FixPunctuations(data)
	data = transformer.FixQuotes(data)

	return data
}
