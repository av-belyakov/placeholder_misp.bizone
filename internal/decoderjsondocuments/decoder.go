package decoderjsondocuments

import (
	"context"
	"encoding/json/v2"
	"errors"
	"strings"

	"github.com/av-belyakov/placeholder_misp.bizone/interfaces"
)

// StartTest инициализация обработки
func JsonDecoder(ctx context.Context, b []byte) (chan interfaces.CustomJsonDecoder, error) {
	ch := make(chan interfaces.CustomJsonDecoder)

	var root any
	if err := json.Unmarshal(b, &root); err != nil {
		return nil, err
	}

	switch root := root.(type) {
	case map[string]any:
		if len(root) == 0 {
			return nil, errors.New("error decoding the json file, it may be empty")
		}
	case []any:
		if len(root) == 0 {
			return nil, errors.New("error decoding the json message, it may be empty")
		}
	default:
		return nil, errors.New("unsupported json: expected object or array")
	}

	go func() {
		collect(ctx, root, "", ch)

		close(ch)
	}()

	return ch, nil
}

// collect обходит дерево и отправляет в канал скалярные значения
func collect(ctx context.Context, node any, branch string, ch chan<- interfaces.CustomJsonDecoder) {
	if ctx.Err() != nil {
		return
	}

	switch v := node.(type) {
	case map[string]any:
		for key, val := range v {
			collect(ctx, val, joinKey(branch, key), ch)

			//collect(ctx, val, branch, ch)
		}

	case []any:
		for _, val := range v {
			//
			// индекс в ветке обязателен, иначе элементы массива
			// перезаписывают друг друга в out
			//
			//collect(ctx, val, joinKey(branch, strconv.Itoa(i)), ch)
			//
			collect(ctx, val, branch, ch)
		}

	case string:
		ch <- &ChanInputSettings{
			FieldName:   leafName(branch),
			ValueType:   "string",
			Value:       v,
			FieldBranch: branch,
		}

	case bool:
		ch <- &ChanInputSettings{
			FieldName:   leafName(branch),
			ValueType:   "bool",
			Value:       v,
			FieldBranch: branch,
		}

	case float64:
		ch <- &ChanInputSettings{
			FieldName:   leafName(branch),
			ValueType:   "float64",
			Value:       v,
			FieldBranch: branch,
		}

	case nil:
		ch <- &ChanInputSettings{
			FieldName:   leafName(branch),
			ValueType:   "nil",
			FieldBranch: branch,
		}
	}
}

func leafName(branch string) string {
	if _, after, ok := strings.CutLast(branch, "."); ok {
		return after
	}

	return branch
}

func joinKey(branch, key string) string {
	if branch == "" {
		return key
	}

	return branch + "." + key
}
