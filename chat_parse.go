package xai

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"go.opentelemetry.io/otel/codes"
)

func (c *Chat) Parse(ctx context.Context, target any) (*Response, error) {
	responseFormat, err := responseFormatForParseTarget(target)
	if err != nil {
		return nil, err
	}
	if c == nil || c.request == nil {
		return nil, fmt.Errorf("%w: chat request is not configured", ErrInvalidOption)
	}
	c.request.ResponseFormat = responseFormat

	request, err := c.makeRequest(1)
	if err != nil {
		return nil, err
	}
	if c.service == nil || c.service.client == nil {
		return nil, fmt.Errorf("%w: chat service is not configured", ErrInvalidOption)
	}
	ctx, span := c.startChatSpan(ctx, "parse", request)
	defer span.End()

	raw, err := c.service.client.GetCompletion(ctx, request)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	var index *int32
	if !c.usesServerSideTools() {
		value := int32(0)
		index = &value
	}
	index = autoDetectCompletionMultiOutputMode(index, raw.GetOutputs())
	response := newResponse(raw, index)
	if err := json.Unmarshal([]byte(response.Content()), target); err != nil {
		return response, err
	}
	span.SetAttributes(c.chatSpanResponseAttributes(response)...)
	return response, nil
}

func responseFormatForParseTarget(target any) (*xaipb.ResponseFormat, error) {
	targetType, err := parseTargetType(target)
	if err != nil {
		return nil, err
	}
	if targetType.Kind() != reflect.Struct {
		return &xaipb.ResponseFormat{FormatType: xaipb.FormatType_FORMAT_TYPE_JSON_OBJECT}, nil
	}
	schema, err := jsonSchemaForStruct(targetType)
	if err != nil {
		return nil, err
	}
	return &xaipb.ResponseFormat{
		FormatType: xaipb.FormatType_FORMAT_TYPE_JSON_SCHEMA,
		Schema:     &schema,
	}, nil
}

func parseTargetType(target any) (reflect.Type, error) {
	if target == nil {
		return nil, fmt.Errorf("%w: parse target must be a non-nil pointer", ErrInvalidOption)
	}
	value := reflect.ValueOf(target)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return nil, fmt.Errorf("%w: parse target must be a non-nil pointer", ErrInvalidOption)
	}
	targetType := value.Type().Elem()
	for targetType.Kind() == reflect.Pointer {
		targetType = targetType.Elem()
	}
	return targetType, nil
}

func jsonSchemaForStruct(targetType reflect.Type) (string, error) {
	schema := map[string]any{
		"type":       "object",
		"properties": jsonSchemaProperties(targetType),
	}
	required := jsonSchemaRequiredFields(targetType)
	if len(required) > 0 {
		schema["required"] = required
	}
	data, err := json.Marshal(schema)
	if err != nil {
		return "", fmt.Errorf("%w: parse target schema must be JSON serializable: %v", ErrInvalidOption, err)
	}
	return string(data), nil
}

func jsonSchemaProperties(targetType reflect.Type) map[string]any {
	properties := make(map[string]any)
	for i := 0; i < targetType.NumField(); i++ {
		field := targetType.Field(i)
		name, _, ok := jsonFieldName(field)
		if !ok {
			continue
		}
		properties[name] = jsonSchemaForType(field.Type)
	}
	return properties
}

func jsonSchemaRequiredFields(targetType reflect.Type) []string {
	var required []string
	for i := 0; i < targetType.NumField(); i++ {
		field := targetType.Field(i)
		name, omitEmpty, ok := jsonFieldName(field)
		if !ok || omitEmpty {
			continue
		}
		required = append(required, name)
	}
	return required
}

func jsonFieldName(field reflect.StructField) (name string, omitEmpty bool, ok bool) {
	if field.PkgPath != "" && !field.Anonymous {
		return "", false, false
	}
	tag := field.Tag.Get("json")
	if tag == "-" {
		return "", false, false
	}
	if tag == "" {
		return field.Name, false, true
	}
	parts := strings.Split(tag, ",")
	if parts[0] == "" {
		name = field.Name
	} else {
		name = parts[0]
	}
	for _, option := range parts[1:] {
		if option == "omitempty" {
			omitEmpty = true
			break
		}
	}
	return name, omitEmpty, true
}

func jsonSchemaForType(targetType reflect.Type) map[string]any {
	for targetType.Kind() == reflect.Pointer {
		targetType = targetType.Elem()
	}
	switch targetType.Kind() {
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Slice, reflect.Array:
		return map[string]any{
			"type":  "array",
			"items": jsonSchemaForType(targetType.Elem()),
		}
	case reflect.Map, reflect.Struct:
		return map[string]any{"type": "object"}
	default:
		return map[string]any{}
	}
}

func (c *Chat) usesServerSideTools() bool {
	if c == nil || c.request == nil {
		return false
	}
	for _, tool := range c.request.GetTools() {
		if tool == nil || tool.GetFunction() == nil {
			return true
		}
	}
	return false
}

func autoDetectCompletionMultiOutputMode(index *int32, outputs []*xaipb.CompletionOutput) *int32 {
	if index == nil || *index != 0 {
		return index
	}
	for _, output := range outputs {
		if output.GetIndex() > 0 {
			return nil
		}
	}
	return index
}
