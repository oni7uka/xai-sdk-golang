# Models and Tokenize Source References

This file records the official Python SDK sources used before implementing the Go SDK Models and Tokenize resource methods.

## Python Source

- `.tmp/xai-sdk-python/src/xai_sdk/models.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/models.py`
- `.tmp/xai-sdk-python/src/xai_sdk/tokenizer.py`
- `.tmp/xai-sdk-python/src/xai_sdk/sync/tokenizer.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/models_pb2.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/models_pb2_grpc.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/tokenize_pb2.py`
- `.tmp/xai-sdk-python/src/xai_sdk/proto/v6/tokenize_pb2_grpc.py`

## Observed Python Behavior

- `models.BaseClient` creates a `models_pb2_grpc.ModelsStub` from the shared API channel.
- `sync.models.Client.list_language_models()` calls `ListLanguageModels(empty_pb2.Empty())` and returns `.models`.
- `sync.models.Client.get_language_model(name)` calls `GetLanguageModel(models_pb2.GetModelRequest(name=name))`.
- `sync.models.Client.list_embedding_models()` calls `ListEmbeddingModels(empty_pb2.Empty())` and returns `.models`.
- `sync.models.Client.get_embedding_model(name)` calls `GetEmbeddingModel(models_pb2.GetModelRequest(name=name))`.
- `sync.models.Client.list_image_generation_models()` calls `ListImageGenerationModels(empty_pb2.Empty())` and returns `.models`.
- `sync.models.Client.get_image_generation_model(name)` calls `GetImageGenerationModel(models_pb2.GetModelRequest(name=name))`.
- `tokenizer.BaseClient` creates a `tokenize_pb2_grpc.TokenizeStub` from the shared API channel.
- `sync.tokenizer.Client.tokenize_text(text, model)` calls `TokenizeText(tokenize_pb2.TokenizeTextRequest(text=text, model=model))` and returns `.tokens`.

## Go Adaptation

- `NewClient` now initializes `Models` and `Tokenize` resources with generated gRPC clients.
- `client.Models.ListLanguageModels(ctx)` returns `[]*xai_api.LanguageModel`.
- `client.Models.GetLanguageModel(ctx, name)` sends `GetModelRequest{Name: name}` and returns `*xai_api.LanguageModel`.
- `client.Models.ListEmbeddingModels(ctx)` returns `[]*xai_api.EmbeddingModel`.
- `client.Models.GetEmbeddingModel(ctx, name)` sends `GetModelRequest{Name: name}` and returns `*xai_api.EmbeddingModel`.
- `client.Models.ListImageGenerationModels(ctx)` returns `[]*xai_api.ImageGenerationModel`.
- `client.Models.GetImageGenerationModel(ctx, name)` sends `GetModelRequest{Name: name}` and returns `*xai_api.ImageGenerationModel`.
- `client.Tokenize.Text(ctx, text, model)` sends `TokenizeTextRequest{Text: text, Model: model}` and returns `[]*xai_api.Token`.
- No wrapper types were added yet; these methods return generated proto messages directly until higher-level convenience behavior is specified by Python source or OpenSpec.

## Verification

```powershell
$root=(Resolve-Path .).Path; $env:GOMODCACHE=Join-Path $root '.tools\gomodcache'; $env:GOCACHE=Join-Path $root '.tools\gocache'; $env:PATH=(Join-Path $root '.tools\go\go\bin') + ';' + $env:PATH; & '.\.tools\go\go\bin\go.exe' test -count=1 ./...
```

The Go tests use an in-process fake Models and Tokenize gRPC server to verify every public method routes to the expected RPC and maps request fields exactly.

## Example Parity

Python source:

- `.tmp/xai-sdk-python/examples/sync/models.py`
- `.tmp/xai-sdk-python/examples/sync/tokenizer.py`

Go adaptation:

- `examples/models/main.go` mirrors the Python list/get operations for language, embedding, and image generation models using Go flags and explicit error handling.
- `examples/tokenizer/main.go` mirrors `client.tokenize.tokenize_text(prompt, model="grok-4.20-non-reasoning")` using `client.Tokenize.Text(ctx, prompt, "grok-4.20-non-reasoning")`.
