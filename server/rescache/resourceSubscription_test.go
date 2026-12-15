package rescache

import (
	"encoding/json"
	"sync"
	"testing"

	"github.com/resgateio/resgate/server/codec"
)

func primitive(raw string) codec.Value {
	return codec.Value{RawMessage: json.RawMessage(raw), Type: codec.ValueTypePrimitive}
}

// marshalConcurrently calls MarshalJSON from several goroutines at once and
// returns each result. Run with -race to detect unsynchronized cache writes.
func marshalConcurrently(t *testing.T, m json.Marshaler) [][]byte {
	t.Helper()
	const n = 16
	var (
		wg    sync.WaitGroup
		start = make(chan struct{})
		out   = make([][]byte, n)
		errs  = make([]error, n)
	)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			out[i], errs[i] = m.MarshalJSON()
		}(i)
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("MarshalJSON call %d returned error: %s", i, err)
		}
	}
	return out
}

func TestModelMarshalJSON_Concurrent(t *testing.T) {
	m := &Model{Values: map[string]codec.Value{
		"foo": primitive(`"bar"`),
		"num": primitive(`42`),
	}}
	want := `{"foo":"bar","num":42}`
	for i, got := range marshalConcurrently(t, m) {
		if string(got) != want {
			t.Errorf("call %d: expected %s, got %s", i, want, got)
		}
	}
}

func TestCollectionMarshalJSON_Concurrent(t *testing.T) {
	c := &Collection{Values: []codec.Value{
		primitive(`"foo"`),
		primitive(`42`),
	}}
	want := `["foo",42]`
	for i, got := range marshalConcurrently(t, c) {
		if string(got) != want {
			t.Errorf("call %d: expected %s, got %s", i, want, got)
		}
	}
}
