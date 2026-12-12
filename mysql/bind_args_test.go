package mysql

import (
	"reflect"
	"testing"
)

func TestBindArgsComments(t *testing.T) {
	const prefix = "SELECT 1--2, 'it\\'s #', `--` # don't bind @x or ?\nWHERE id IN ("
	got, args, err := bindArgs(prefix+"@p1)", []int{1, 2})
	if err != nil || got != prefix+"?,?)" || !reflect.DeepEqual(args, []any{1, 2}) {
		t.Fatalf("bindArgs() = %q, %#v, %v", got, args, err)
	}
}
