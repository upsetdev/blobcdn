package js

import (
	"regexp"
	"strings"
)

// Value is a parsed query value, mirroring what the qs package produces:
// string, true (only inside objects), *Array or *Object. A nil element inside
// an Array is a hole (undefined).
type Value any

// Array is a JavaScript array; nil items are holes.
type Array struct{ Items []Value }

// Object is a plain JavaScript object with insertion-ordered keys.
type Object struct {
	keys []string
	m    map[string]Value
}

func newObject() *Object { return &Object{m: map[string]Value{}} }

// Get returns the property k and whether it exists.
func (o *Object) Get(k string) (Value, bool) {
	v, ok := o.m[k]
	return v, ok
}

func (o *Object) set(k string, v Value) {
	if _, ok := o.m[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.m[k] = v
}

// ToString converts v like JavaScript's String(v).
func ToString(v Value) string {
	switch v := v.(type) {
	case nil:
		return "undefined"
	case string:
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	case *Array:
		parts := make([]string, len(v.Items))
		for i, item := range v.Items {
			if item != nil {
				parts[i] = ToString(item)
			}
		}
		return strings.Join(parts, ",")
	default:
		return "[object Object]"
	}
}

// Truthy mirrors JavaScript truthiness for query values.
func Truthy(v Value) bool {
	switch v := v.(type) {
	case nil:
		return false
	case string:
		return v != ""
	case bool:
		return v
	}
	return true
}

func isObjectLike(v Value) bool {
	switch v.(type) {
	case *Array, *Object:
		return true
	}
	return false
}

// concat implements [].concat(values...).
func concat(values ...Value) *Array {
	out := &Array{}
	for _, v := range values {
		if a, ok := v.(*Array); ok {
			out.Items = append(out.Items, a.Items...)
		} else {
			out.Items = append(out.Items, v)
		}
	}
	return out
}

const (
	qsArrayLimit     = 20
	qsDepth          = 5
	qsParameterLimit = 1000
)

var (
	qsBracketOpen  = regexp.MustCompile(`(?i)%5B`)
	qsBracketClose = regexp.MustCompile(`(?i)%5D`)
	qsSegment      = regexp.MustCompile(`\[[^\[\]]*\]`)
)

// ParseQuery parses a raw query string exactly like Express 4's "extended"
// query parser: qs.parse(str, { allowPrototypes: true }) with qs 6.13.
func ParseQuery(str string) *Object {
	obj := newObject()
	if str == "" {
		return obj
	}

	// parseValues
	clean := qsBracketOpen.ReplaceAllString(str, "[")
	clean = qsBracketClose.ReplaceAllString(clean, "]")
	parts := strings.Split(clean, "&")
	if len(parts) > qsParameterLimit {
		parts = parts[:qsParameterLimit]
	}
	temp := newObject()
	for _, part := range parts {
		pos := strings.Index(part, "]=")
		if pos == -1 {
			pos = strings.Index(part, "=")
		} else {
			pos++
		}
		var key string
		var val Value
		if pos == -1 {
			key, val = qsDecode(part), ""
		} else {
			key, val = qsDecode(part[:pos]), qsDecode(part[pos+1:])
		}
		if existing, ok := temp.Get(key); ok {
			temp.set(key, concat(existing, val))
		} else {
			temp.set(key, val)
		}
	}

	var result Value = obj
	for _, key := range temp.keys {
		result = merge(result, parseKeys(key, temp.m[key]))
	}
	compact(result)
	if o, ok := result.(*Object); ok {
		return o
	}
	return obj
}

func qsDecode(s string) string {
	s = strings.ReplaceAll(s, "+", " ")
	if d, ok := DecodeURIComponent(s); ok {
		return d
	}
	return s
}

func parseKeys(key string, val Value) Value {
	if key == "" {
		return nil
	}
	var chain []string
	first := qsSegment.FindStringIndex(key)
	parent := key
	if first != nil {
		parent = key[:first[0]]
	}
	if parent != "" {
		chain = append(chain, parent)
	}
	segments := qsSegment.FindAllStringIndex(key, -1)
	i := 0
	for ; i < len(segments) && i < qsDepth; i++ {
		chain = append(chain, key[segments[i][0]:segments[i][1]])
	}
	if i < len(segments) {
		// qs wraps whatever is left after the depth limit, starting at the
		// next segment, in one more pair of brackets.
		chain = append(chain, "["+key[segments[i][0]:]+"]")
	}
	return parseObject(chain, val)
}

func parseObject(chain []string, val Value) Value {
	leaf := val
	for i := len(chain) - 1; i >= 0; i-- {
		root := chain[i]
		if root == "[]" {
			leaf = concat(leaf)
			continue
		}
		clean := root
		if strings.HasPrefix(root, "[") && strings.HasSuffix(root, "]") && len(root) >= 2 {
			clean = root[1 : len(root)-1]
		}
		index := ParseInt(clean)
		if root != clean && FormatNumber(index) == clean && index >= 0 && index <= qsArrayLimit {
			arr := &Array{Items: make([]Value, int(index)+1)}
			arr.Items[int(index)] = leaf
			leaf = arr
			continue
		}
		obj := newObject()
		if clean != "__proto__" {
			obj.set(clean, leaf)
		}
		leaf = obj
	}
	return leaf
}

func arrayToObject(a *Array) *Object {
	obj := newObject()
	for i, item := range a.Items {
		if item != nil {
			obj.set(FormatNumber(float64(i)), item)
		}
	}
	return obj
}

func ownKeys(v Value) ([]string, func(string) Value) {
	switch v := v.(type) {
	case *Array:
		o := arrayToObject(v)
		return o.keys, func(k string) Value { return o.m[k] }
	case *Object:
		return v.keys, func(k string) Value { return v.m[k] }
	}
	return nil, nil
}

// merge is qs's utils.merge.
func merge(target, source Value) Value {
	if !Truthy(source) {
		return target
	}

	if !isObjectLike(source) {
		switch t := target.(type) {
		case *Array:
			t.Items = append(t.Items, source)
		case *Object:
			t.set(ToString(source), true)
		default:
			return &Array{Items: []Value{target, source}}
		}
		return target
	}

	if !isObjectLike(target) {
		return concat(target, source)
	}

	tArr, tIsArr := target.(*Array)
	sArr, sIsArr := source.(*Array)
	if tIsArr && sIsArr {
		for i, item := range sArr.Items {
			if item == nil {
				continue // forEach skips holes
			}
			if i < len(tArr.Items) && tArr.Items[i] != nil {
				if isObjectLike(tArr.Items[i]) && isObjectLike(item) {
					tArr.Items[i] = merge(tArr.Items[i], item)
				} else {
					tArr.Items = append(tArr.Items, item)
				}
			} else {
				for len(tArr.Items) <= i {
					tArr.Items = append(tArr.Items, nil)
				}
				tArr.Items[i] = item
			}
		}
		return tArr
	}

	var acc *Object
	if tIsArr {
		acc = arrayToObject(tArr)
	} else {
		acc = target.(*Object)
	}
	keys, get := ownKeys(source)
	for _, k := range keys {
		value := get(k)
		if existing, ok := acc.Get(k); ok {
			acc.set(k, merge(existing, value))
		} else {
			acc.set(k, value)
		}
	}
	return acc
}

// compact removes holes from every nested array, like qs's utils.compact.
func compact(v Value) {
	switch v := v.(type) {
	case *Object:
		for _, k := range v.keys {
			v.m[k] = compactValue(v.m[k])
		}
	case *Array:
		for i, item := range v.Items {
			v.Items[i] = compactValue(item)
		}
	}
}

func compactValue(v Value) Value {
	compact(v)
	if a, ok := v.(*Array); ok {
		dense := &Array{}
		for _, item := range a.Items {
			if item != nil {
				dense.Items = append(dense.Items, item)
			}
		}
		return dense
	}
	return v
}
