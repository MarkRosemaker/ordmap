package ordmap_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"reflect"
	"testing"
)

func TestUnmarshalJSONFrom(t *testing.T) {
	t.Parallel()

	const want = `{"foo":{"foo":"foo","bar":1},"bar":{"foo":"foo","bar":1},"baz":{"foo":"foo","bar":1},"qux":{"foo":"","bar":0},"moo":{"foo":"","bar":0},"one":{"foo":"","bar":0},"two":{"foo":"","bar":0},"three":{"foo":"","bar":0}}`

	for _, tc := range []struct {
		name string
		om   any
	}{
		{"user defined ordered map", UserDefinedOrderedMap{}},
		{"ordered map", OrderedMap{}},
		{"ordered map with pointer value", OrderedMapPointer{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := json.Unmarshal([]byte(want), &tc.om); err != nil {
				t.Fatal(err)
			}

			got, err := json.Marshal(tc.om)
			if err != nil {
				t.Fatal(err)
			}

			if string(got) != want {
				t.Fatalf("got: %v, want: %v", string(got), want)
			}
		})
	}
}

func TestUnmarshal_Errors(t *testing.T) {
	t.Parallel()

	for _, testType := range []struct {
		name string
		tp   reflect.Type
		val  reflect.Type
	}{
		{
			"user defined ordered map",
			reflect.TypeFor[UserDefinedOrderedMap](), reflect.TypeFor[ValueWithIndex](),
		},
		{
			"ordered map",
			reflect.TypeFor[OrderedMap](), reflect.TypeFor[Value](),
		},
		{
			"ordered map with pointer value",
			reflect.TypeFor[OrderedMapPointer](), reflect.TypeFor[Value](),
		},
	} {
		t.Run(testType.name, func(t *testing.T) {
			t.Parallel()

			t.Run("invalid key", func(t *testing.T) {
				t.Parallel()

				err := json.Unmarshal([]byte(`{1}`), reflect.New(testType.tp).Interface())

				synErr := errAs[jsontext.SyntacticError](t, err)
				if synErr.JSONPointer != "" {
					t.Fatalf("got: %v, want: %v", synErr.JSONPointer, "")
				}

				if synErr.Err == nil {
					t.Fatal("expected error")
				} else if want := `object member name must be a string`; synErr.Err.Error() != want {
					t.Fatalf("got: %q, want: %v", synErr.Err, want)
				}
			})

			t.Run("empty", func(t *testing.T) {
				t.Parallel()

				err := json.Unmarshal(nil, reflect.New(testType.tp).Interface())

				syntErr := errAs[jsontext.SyntacticError](t, err)
				if !errors.Is(syntErr.Err, io.ErrUnexpectedEOF) {
					t.Fatalf("want: %q, got: %q", io.ErrUnexpectedEOF, syntErr.Err)
				}
			})

			for _, tc := range []struct {
				name string
				data string
				err  string
			}{
				{"string instead of object", `""`, `expected {, got string`},
				{
					"missing string for object name", `{"foo":{"foo":"foo","bar":1`,
					`["foo"]: jsontext: unexpected EOF within "/foo" after offset 27`,
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					t.Parallel()

					err := json.Unmarshal([]byte(tc.data), reflect.New(testType.tp).Interface())

					semErr := errAs[json.SemanticError](t, err)
					if semErr.GoType != testType.tp {
						t.Fatalf("got: %v, want: %v", semErr.GoType, testType.tp)
					}

					if semErr.Err == nil {
						t.Fatal("expected error")
					} else if semErr.Err.Error() != tc.err {
						t.Fatalf("got: %q, want: %q", err, tc.err)
					}
				})
			}

			t.Run("missing string for object name", func(t *testing.T) {
				t.Parallel()

				err := json.Unmarshal([]byte(`{"foo":1}`), reflect.New(testType.tp).Interface())

				semErr := errAs[json.SemanticError](t, err)
				if semErr.GoType != testType.tp {
					t.Fatalf("got: %v, want: %v", semErr.GoType, testType.tp)
				}

				semErr = errAs[json.SemanticError](t, semErr.Err)
				if semErr.GoType != testType.val {
					t.Fatalf("got: %v, want: %v", semErr.GoType, testType.val)
				}

				if semErr.Err != nil {
					t.Fatal(err)
				}
			})
		})
	}
}

func TestUnmarshalJSONFrom_Null(t *testing.T) {
	t.Parallel()

	t.Run("in place of the map", func(t *testing.T) {
		t.Parallel()

		out := struct {
			A UserDefinedOrderedMap
			B OrderedMap
		}{A: UserDefinedOrderedMap{"foo": {}}, B: OrderedMap{"foo": {}}}
		if err := json.Unmarshal([]byte(`{"A":null,"B":null}`), &out); err != nil {
			t.Fatal(err)
		}

		if out.A != nil || out.B != nil {
			t.Fatalf("want nil maps, got: %v", out)
		}
	})

	t.Run("in place of a pointer that holds the index", func(t *testing.T) {
		t.Parallel()

		var om UserDefinedOrderedMap

		err := json.Unmarshal([]byte(`{"foo":null}`), &om)
		if want := `["foo"]: null cannot keep its place in the order`; err == nil {
			t.Fatal("expected error")
		} else if semErr := errAs[json.SemanticError](t, err); semErr.Err.Error() != want {
			t.Fatalf("got: %q, want: %q", semErr.Err, want)
		}
	})

	t.Run("in place of a pointer in an OrderedMap", func(t *testing.T) {
		t.Parallel()

		const want = `{"foo":null,"bar":{"foo":"","bar":0}}`

		var om OrderedMapPointer
		if err := json.Unmarshal([]byte(want), &om); err != nil {
			t.Fatal(err)
		}

		if got, err := json.Marshal(om); err != nil {
			t.Fatal(err)
		} else if string(got) != want {
			t.Fatalf("got: %s, want: %s", got, want)
		}
	})
}
