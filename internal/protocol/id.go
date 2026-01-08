package protocol

import (
	"fmt"
	"math"
	"sync/atomic"
)

var uID atomic.Int64

// request response identifier
type rID struct {
	value any // note :: jsonrpc expects numeric or string
}

func GenerateID() rID {
	return rID{value: uID.Add(1)}
}

func (id rID) Value() any {
	return id.value
}

func parseID(raw any) (rID, *ResponseError) {
	var id rID

	switch val := raw.(type) {
	case string:
		id.value = val

	case float64:
		if math.Trunc(val) != val {
			msg := fmt.Sprintf("invalid id: %f", val)
			return id, NewParseError(msg)
		}
		id.value = int64(val)

	default:
		msg := fmt.Sprintf("unkown id type %T: %#v", val, val)
		return id, NewParseError(msg)
	}

	return id, nil
}
