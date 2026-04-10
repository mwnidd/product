package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

type CreateProductRequest struct {
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	SalePrice   *float64 `json:"sale_price"`
	Price       float64  `json:"price"`
}

type OptionalString struct {
	Set   bool
	Value string
}

func (o *OptionalString) UnmarshalJSON(data []byte) error {
	o.Set = true
	if bytes.Equal(data, []byte("null")) {
		return errors.New("must not be null")
	}
	return json.Unmarshal(data, &o.Value)
}

type OptionalFloat64 struct {
	Set   bool
	Value float64
}

func (o *OptionalFloat64) UnmarshalJSON(data []byte) error {
	o.Set = true
	if bytes.Equal(data, []byte("null")) {
		return errors.New("must not be null")
	}
	return json.Unmarshal(data, &o.Value)
}

type NullableString struct {
	Set   bool
	Value *string
}

func (n *NullableString) UnmarshalJSON(data []byte) error {
	n.Set = true
	if bytes.Equal(data, []byte("null")) {
		n.Value = nil
		return nil
	}

	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	n.Value = &value
	return nil
}

type NullableFloat64 struct {
	Set   bool
	Value *float64
}

func (n *NullableFloat64) UnmarshalJSON(data []byte) error {
	n.Set = true
	if bytes.Equal(data, []byte("null")) {
		n.Value = nil
		return nil
	}

	var value float64
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	n.Value = &value
	return nil
}

type PatchProductRequest struct {
	Name        OptionalString  `json:"name"`
	Description NullableString  `json:"description"`
	SalePrice   NullableFloat64 `json:"sale_price"`
	Price       OptionalFloat64 `json:"price"`
}

func decodeBody[T any](raw []byte, target *T) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("decode request: %w", err)
	}

	return nil
}
