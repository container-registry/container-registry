// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package fact builds an audit description from literal text and typed facts,
// so every value the text shows is also available as a structured field.
package fact

import (
	"fmt"
	"strings"
)

// Fact is one value an audit description shows. Value is a string, bool or int64.
type Fact struct {
	Key   string
	Value any
}

type part struct {
	text  string
	fact  *Fact
	shown bool
}

// Text is a description made of literal text and facts. The zero value is empty.
type Text struct {
	parts []part
}

// Lit appends literal text, which must not contain values from the event.
func (t Text) Lit(s string) Text {
	return t.add(part{text: s})
}

// Fact appends a fact shown as fmt.Sprint(v).
func (t Text) Fact(key string, v any) Text {
	return t.Shown(key, v, fmt.Sprint(v))
}

// Shown appends a fact shown as the given text, such as a label or a cut value.
func (t Text) Shown(key string, v any, shown string) Text {
	return t.add(part{text: shown, fact: &Fact{Key: key, Value: v}, shown: true})
}

// Carry adds a fact this text does not show as a value, such as a part of the
// resource or a flag the text only names.
func (t Text) Carry(key string, v any) Text {
	return t.add(part{fact: &Fact{Key: key, Value: v}})
}

// Append appends the parts of another text.
func (t Text) Append(o Text) Text {
	t.parts = append(t.parts[:len(t.parts):len(t.parts)], o.parts...)
	return t
}

func (t Text) add(p part) Text {
	t.parts = append(t.parts[:len(t.parts):len(t.parts)], p)
	return t
}

// String renders the description.
func (t Text) String() string {
	var b strings.Builder
	for _, p := range t.parts {
		b.WriteString(p.text)
	}
	return b.String()
}

// Facts returns the facts in order.
func (t Text) Facts() []Fact {
	var facts []Fact
	for _, p := range t.parts {
		if p.fact != nil {
			facts = append(facts, *p.fact)
		}
	}
	return facts
}

// Skeleton renders the literal text with each shown fact as {key}.
func (t Text) Skeleton() string {
	var b strings.Builder
	for _, p := range t.parts {
		switch {
		case p.fact == nil:
			b.WriteString(p.text)
		case p.shown:
			b.WriteString("{" + p.fact.Key + "}")
		}
	}
	return b.String()
}
