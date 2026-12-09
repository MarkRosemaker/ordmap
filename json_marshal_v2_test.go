package ordmap_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"iter"
	"reflect"
	"testing"

	"github.com/MarkRosemaker/ordmap"
)

func TestMarshalJSONTo(t *testing.T) {
	t.Parallel()

	const want = `{"foo":{"foo":"a","bar":6},"bar":{"foo":"b","bar":7},"baz":{"foo":"c","bar":8}}`

	t.Run("user defined ordered map", func(t *testing.T) {
		t.Parallel()

		om := UserDefinedOrderedMap{
			"foo": &ValueWithIndex{Foo: "a", Bar: 6, idx: 1},
			"bar": &ValueWithIndex{Foo: "b", Bar: 7, idx: 2},
		}

		om["baz"] = &ValueWithIndex{Foo: "c", Bar: 8}

		got, err := json.Marshal(om)
		if err != nil {
			t.Fatal(err)
		}

		if want != string(got) {
			t.Fatalf("got: %v, want: %v", string(got), want)
		}

		got, err = json.Marshal(UserDefinedOrderedMap{
			"qux": nil,
		})
		if err != nil {
			t.Fatal(err)
		}

		if want := `{"qux":null}`; want != string(got) {
			t.Fatalf("got: %v, want: %v", string(got), want)
		}
	})

	t.Run("ordered map", func(t *testing.T) {
		t.Parallel()

		var om OrderedMap
		om.Set("foo", Value{Foo: "a", Bar: 6})
		om.Set("bar", Value{Foo: "b", Bar: 7})
		om["baz"] = ordmap.Value[Value]{V: Value{Foo: "c", Bar: 8}}

		got, err := json.Marshal(om)
		if err != nil {
			t.Fatal(err)
		}

		if want != string(got) {
			t.Fatalf("got: %v, want: %v", string(got), want)
		}

		got, err = json.Marshal(OrderedMap{
			"qux": ordmap.Value[Value]{},
		})
		if err != nil {
			t.Fatal(err)
		}

		if want := `{"qux":{"foo":"","bar":0}}`; want != string(got) {
			t.Fatalf("got: %v, want: %v", string(got), want)
		}
	})

	t.Run("ordered map with pointer value", func(t *testing.T) {
		t.Parallel()

		var om OrderedMapPointer
		om.Set("foo", &Value{Foo: "a", Bar: 6})
		om.Set("bar", &Value{Foo: "b", Bar: 7})
		om["baz"] = ordmap.Value[*Value]{V: &Value{Foo: "c", Bar: 8}}

		got, err := json.Marshal(om)
		if err != nil {
			t.Fatal(err)
		}

		if want != string(got) {
			t.Fatalf("got: %v, want: %v", string(got), want)
		}

		got, err = json.Marshal(OrderedMapPointer{
			"qux": ordmap.Value[*Value]{},
		})
		if err != nil {
			t.Fatal(err)
		}

		if want := `{"qux":null}`; want != string(got) {
			t.Fatalf("got: %v, want: %v", string(got), want)
		}
	})
}

// a struct that cannot be marshalled.
type impossibleToMarshal struct{ err error }

var _ json.MarshalerTo = (*impossibleToMarshal)(nil)

func (imp impossibleToMarshal) MarshalJSONTo(*jsontext.Encoder) error {
	return imp.err
}

// a map which has keys that cannot be marshalled.
type cannotMarshalKey map[impossibleToMarshal]*ValueWithIndex

func (om cannotMarshalKey) ByIndex() iter.Seq2[impossibleToMarshal, *ValueWithIndex] {
	return ordmap.ByIndex(om, func(v *ValueWithIndex) int { return v.idx })
}

var _ json.MarshalerTo = (*cannotMarshalKey)(nil)

func (om cannotMarshalKey) MarshalJSONTo(enc *jsontext.Encoder) error {
	return ordmap.MarshalJSONTo(&om, enc)
}

var _ json.UnmarshalerFrom = (*cannotMarshalKey)(nil)

func (om *cannotMarshalKey) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return ordmap.UnmarshalJSONFrom(om, dec,
		func(v *ValueWithIndex, i int) *ValueWithIndex { v.idx = i; return v })
}

// a map which has values that cannot be marshalled.
type cannotMarshalValue map[string]*impossibleToMarshal

func (om cannotMarshalValue) ByIndex() iter.Seq2[string, *impossibleToMarshal] {
	return ordmap.ByIndex(om, func(v *impossibleToMarshal) int { return 0 })
}

var _ json.MarshalerTo = (*cannotMarshalValue)(nil)

func (om cannotMarshalValue) MarshalJSONTo(enc *jsontext.Encoder) error {
	return ordmap.MarshalJSONTo(&om, enc)
}

var _ json.UnmarshalerFrom = (*cannotMarshalValue)(nil)

func (om *cannotMarshalValue) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return ordmap.UnmarshalJSONFrom(om, dec,
		func(v *impossibleToMarshal, i int) *impossibleToMarshal { return v })
}

func TestMarshalJSONTo_Errors(t *testing.T) {
	t.Parallel()

	someErr := errors.New("some error")

	t.Run("marshalling key", func(t *testing.T) {
		t.Parallel()

		_, err := json.Marshal(cannotMarshalKey{
			impossibleToMarshal{err: someErr}: &ValueWithIndex{},
		})

		semErr := errAs[json.SemanticError](t, err)
		if goType := reflect.TypeFor[impossibleToMarshal](); semErr.GoType != goType {
			t.Fatalf("got: %v, want: %v", semErr.GoType, goType)
		} else if !errors.Is(semErr.Err, someErr) {
			t.Fatalf("got: %v, want: %v", err, someErr)
		}
	})

	t.Run("marshalling value", func(t *testing.T) {
		t.Parallel()

		_, err := json.Marshal(cannotMarshalValue{
			"foo": &impossibleToMarshal{err: someErr},
		})

		semErr := errAs[json.SemanticError](t, err)
		if goType := reflect.TypeFor[cannotMarshalValue](); semErr.GoType != goType {
			t.Fatalf("got: %v, want: %v", semErr.GoType, goType)
		}

		semErr = errAs[json.SemanticError](t, semErr.Err)
		if goType := reflect.TypeFor[impossibleToMarshal](); semErr.GoType != goType {
			t.Fatalf("got: %v, want: %v", semErr.GoType, goType)
		} else if !errors.Is(semErr.Err, someErr) {
			t.Fatalf("got: %v, want: %v", err, someErr)
		}
	})
}

func errAs[T any, E interface {
	*T
	error
}](t *testing.T, err error,
) E {
	t.Helper()

	var zero T

	target := E(&zero)
	if !errors.As(err, &target) {
		t.Fatalf("want: %T, got: %T", target, err)
	}

	return target
}
