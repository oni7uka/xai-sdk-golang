# xAI Python SDK To Go SDK Parity Matrix

This matrix maps the official Python SDK public surface to the Go SDK surface. It is derived from the official Python source under `.tmp/xai-sdk-python/src/xai_sdk`, the official Python examples, and the Go source/reference notes in this repository.

| Python SDK | Go SDK | Status |
|---|---|---|
| `xai_sdk.Client(api_key=..., management_api_key=..., api_host=..., management_api_host=..., metadata=..., timeout=..., use_insecure_channel=...)` | `xai.NewClient(xai.WithAPIKey(...), xai.WithManagementAPIKey(...), xai.WithHost(...), xai.WithManagementHost(...), xai.WithMetadata(...), xai.WithTimeout(...), xai.WithInsecure())` | Complete |
| `xai_sdk.AsyncClient(...)` | Same `xai.Client` with `context.Context` and goroutines | Go adaptation |
| `client.close()` | `client.Close()` | Complete |
| `client.auth.get_api_key_info()` | `client.Auth.GetAPIKeyInfo(ctx)` | Complete |
| `client.models.list_language_models()` | `client.Models.ListLanguageModels(ctx)` | Complete |
| `client.models.get_language_model(name)` | `client.Models.GetLanguageModel(ctx, name)` | Complete |
| `client.models.list_embedding_models()` | `client.Models.ListEmbeddingModels(ctx)` | Complete |
| `client.models.get_embedding_model(name)` | `client.Models.GetEmbeddingModel(ctx, name)` | Complete |
| `client.models.list_image_generation_models()` | `client.Models.ListImageGenerationModels(ctx)` | Complete |
| `client.models.get_image_generation_model(name)` | `client.Models.GetImageGenerationModel(ctx, name)` | Complete |
| `client.tokenize.tokenize_text(text, model)` | `client.Tokenize.Text(ctx, text, model)` | Complete |
| `client.chat.create(model, ...)` | `client.Chat.Create(model, options...)` | Complete |
| `chat.append(message_or_response)` | `chat.Append(items...)` | Complete |
| `chat.sample()` | `chat.Sample(ctx)` | Complete |
| `chat.sample_batch(n)` | `chat.SampleBatch(ctx, n)` | Complete, deprecated parity |
| `chat.stream()` | `chat.Stream(ctx)` with `Next`, `Chunk`, `Response`, `Err`, `Close` | Complete |
| `chat.stream_batch(n)` | `chat.StreamBatch(ctx, n)` | Complete, deprecated parity |
| `chat.parse(Model)` | `chat.Parse(ctx, &target)` | Complete, Go schema adaptation |
| `chat.defer(timeout=..., interval=...)` | `chat.Defer(ctx, xai.WithPollTimeout(...), xai.WithPollInterval(...))` | Complete |
| `chat.defer_batch(n, timeout=..., interval=...)` | `chat.DeferBatch(ctx, n, options...)` | Complete, deprecated parity |
| `chat.compact()` | `chat.Compact(ctx)` | Complete |
| `client.chat.compact_context(model, messages)` | `client.Chat.CompactContext(ctx, model, messages...)` | Complete |
| `client.chat.get_stored_completion(response_id)` | `client.Chat.GetStoredCompletion(ctx, responseID)` | Complete |
| `client.chat.delete_stored_completion(response_id)` | `client.Chat.DeleteStoredCompletion(ctx, responseID)` | Complete |
| `user(...)` | `xai.User(...)`, `xai.UserE(...)`, `xai.MustUser(...)` | Complete; `UserE` returns Go errors for dynamic invalid content |
| `assistant(...)` | `xai.Assistant(...)`, `xai.AssistantE(...)`, `xai.MustAssistant(...)` | Complete; `AssistantE` returns Go errors for dynamic invalid content |
| `system(...)` | `xai.System(...)`, `xai.SystemE(...)`, `xai.MustSystem(...)` | Complete; `SystemE` returns Go errors for dynamic invalid content |
| `developer(...)` | `xai.Developer(...)`, `xai.DeveloperE(...)`, `xai.MustDeveloper(...)` | Complete; `DeveloperE` returns Go errors for dynamic invalid content |
| `tool_result(result, tool_call_id=...)` | `xai.ToolResult(result, xai.WithToolCallID(...))` | Complete |
| `text(content)` | `xai.Text(content)` | Complete |
| `image(url, detail=...)` | `xai.Image(url, xai.WithImageDetail(...))` | Complete |
| `file(file_id=..., data=..., url=...)` | `xai.File(xai.FileID(...))`, `xai.File(xai.FileData(...))`, `xai.File(xai.FileURL(...))` | Complete |
| `tool(name, description, parameters)` | `xai.Tool(name, description, parameters)` | Complete |
| `required_tool(name)` | `xai.RequiredTool(name)` | Complete |
| `SearchParameters(...)` | `xai.SearchParameters{...}.Proto()` or `xai.WithSearch(...)` | Complete |
| `web_source(...)` | `xai.WebSource(...)` | Complete |
| `news_source(...)` | `xai.NewsSource(...)` | Complete |
| `x_source(...)` | `xai.XSource(...)` | Complete |
| `rss_source(...)` | `xai.RSSSource(...)` | Complete |
| `web_search(...)` | `xai.WebSearch(...)` | Complete |
| `x_search(...)` | `xai.XSearchTool(...)` | Complete |
| `code_execution()` | `xai.CodeExecution()` | Complete |
| `collections_search(...)` | `xai.CollectionsSearch(...)` | Complete |
| `mcp(...)` | `xai.MCPTool(...)` | Complete |
| `attachment_search(...)` | `xai.AttachmentSearch(...)` | Complete |
| `get_tool_call_type(tool_call)` | `xai.GetToolCallType(toolCall)` | Complete |
| `client.image.prepare(prompt, model, ...)` | `client.Image.Prepare(prompt, model, options...)` | Complete |
| `client.image.sample(prompt, model, ...)` | `client.Image.Sample(ctx, prompt, model, options...)` | Complete |
| `client.image.sample_batch(prompt, model, n, ...)` | `client.Image.SampleBatch(ctx, prompt, model, n, options...)` | Complete, deprecated parity |
| `ImageResponse.image()` | `imageResponse.Image(ctx)` | Complete |
| `ImageResponse.url/base64/file_output/...` | `URL`, `Base64`, `FileOutput`, `StorageError`, `PublicURL`, `PublicURLError` | Complete |
| `client.video.prepare(prompt, model, ...)` | `client.Video.Prepare(prompt, model, options...)` | Complete |
| `client.video.prepare_extension(prompt, model, ...)` | `client.Video.PrepareExtension(prompt, model, options...)` | Complete |
| `client.video.start(prompt, model, ...)` | `client.Video.Start(ctx, prompt, model, options...)` | Complete |
| `client.video.get(request_id)` | `client.Video.Get(ctx, requestID)` | Complete |
| `client.video.generate(prompt, model, ...)` | `client.Video.Generate(ctx, prompt, model, options...)` | Complete |
| `client.video.extend_start(prompt, model, ...)` | `client.Video.ExtendStart(ctx, prompt, model, options...)` | Complete |
| `client.video.extend(prompt, model, ...)` | `client.Video.Extend(ctx, prompt, model, options...)` | Complete |
| `VideoResponse.url/duration/file_output/...` | `URL`, `Duration`, `FileOutput`, `StorageError`, `PublicURL`, `PublicURLError` | Complete |
| `client.files.upload(file, ...)` | `client.Files.Upload(ctx, xai.FilePath/FileBytes/FileReader, options...)` | Complete |
| `client.files.batch_upload(files, ...)` | `client.Files.BatchUpload(ctx, sources, options...)` | Complete |
| `client.files.list(...)` | `client.Files.List(ctx, options...)` | Complete |
| `client.files.get(file_id)` | `client.Files.Get(ctx, fileID)` | Complete |
| `client.files.delete(file_id)` | `client.Files.Delete(ctx, fileID)` | Complete |
| `client.files.content(file_id)` | `client.Files.Content(ctx, fileID)` | Complete |
| `client.files.create_public_url(file_id, ...)` | `client.Files.CreatePublicURL(ctx, fileID, options...)` | Complete |
| `client.files.revoke_public_url(file_id)` | `client.Files.RevokePublicURL(ctx, fileID)` | Complete |
| `client.batch.create(name, ...)` | `client.Batch.Create(ctx, name, options...)` | Complete |
| `client.batch.add(batch_id, requests)` | `client.Batch.Add(ctx, batchID, requests...)` | Complete |
| `client.batch.get(batch_id)` | `client.Batch.Get(ctx, batchID)` | Complete |
| `client.batch.cancel(batch_id)` | `client.Batch.Cancel(ctx, batchID)` | Complete |
| `client.batch.list(...)` | `client.Batch.List(ctx, options...)` | Complete |
| `client.batch.list_batch_requests(batch_id, ...)` | `client.Batch.ListRequests(ctx, batchID, options...)` | Complete |
| `client.batch.list_batch_results(batch_id, ...)` | `client.Batch.ListResults(ctx, batchID, options...)` | Complete |
| `client.collections.create(...)` | `client.Collections.Create(ctx, name, options...)` | Complete |
| `client.collections.list(...)` | `client.Collections.List(ctx, options...)` | Complete |
| `client.collections.get(collection_id)` | `client.Collections.Get(ctx, collectionID)` | Complete |
| `client.collections.update(collection_id, ...)` | `client.Collections.Update(ctx, collectionID, options...)` | Complete |
| `client.collections.delete(collection_id)` | `client.Collections.Delete(ctx, collectionID)` | Complete |
| `client.collections.search(query, collection_ids, ...)` | `client.Collections.Search(ctx, query, collectionIDs, options...)` | Complete |
| `client.collections.upload_document(collection_id, ...)` | `client.Collections.UploadDocument(ctx, collectionID, source, options...)` | Complete |
| `client.collections.add_existing_document(collection_id, file_id, ...)` | `client.Collections.AddExistingDocument(ctx, collectionID, fileID, options...)` | Complete |
| `client.collections.list_documents(collection_id, ...)` | `client.Collections.ListDocuments(ctx, collectionID, options...)` | Complete |
| `client.collections.get_document(file_id, collection_id)` | `client.Collections.GetDocument(ctx, collectionID, fileID)` | Complete, Go argument order adaptation |
| `client.collections.batch_get_documents(collection_id, file_ids)` | `client.Collections.BatchGetDocuments(ctx, collectionID, fileIDs)` | Complete |
| `client.collections.remove_document(collection_id, file_id)` | `client.Collections.RemoveDocument(ctx, collectionID, fileID)` | Complete |
| `client.collections.update_document(collection_id, file_id, ...)` | `client.Collections.UpdateDocument(ctx, collectionID, fileID, options...)` | Complete |
| `client.collections.reindex_document(collection_id, file_id)` | `client.Collections.ReindexDocument(ctx, collectionID, fileID)` | Complete |
| `client.collections.generate_description(collection_id)` | `client.Collections.GenerateDescription(ctx, collectionID)` | Complete |
| `cost_usd_from_usage(usage)` | `xai.CostUSDFromUsage(usage)` | Complete |
| `response.cost_usd` | `response.CostUSD()` | Complete |
| `xai_sdk.telemetry.Telemetry(provider=None)` | `xai.SetupTelemetry(ctx, options...)` | Complete |
| `Telemetry.setup_console_exporter(...)` | `xai.WithConsoleExporter(writer)` | Complete |
| `Telemetry.setup_otlp_exporter(endpoint=..., headers=..., timeout=...)` | `xai.WithOTLPEndpoint(...)`, `xai.WithOTLPHeaders(...)`, `xai.WithOTLPTimeout(...)`, `xai.WithOTLPProtocol(...)` | Complete |
| `get_tracer(name)` disable behavior | SDK internal tracer honors `XAI_SDK_DISABLE_TRACING` | Complete |
| `should_disable_sensitive_attributes()` | `xai.ShouldDisableSensitiveTelemetryAttributes()` | Complete |
| `.proto` wrapper escape hatch | `Raw()` methods on response wrappers and generated packages under `proto/...` | Complete |

## Remaining Gaps

- Python-style telemetry attributes are implemented for Auth, Models, Tokenize, chat sampling/streaming/parse/deferred paths, image sample/sample_batch paths, video start/generate/extend paths, Files upload/delete resource spans, and Collections mutating/document resource spans. Batch has no official Python resource-level telemetry spans beyond the generic RPC layer.
- Optional live integration tests are intentionally not enabled unless credentials are configured.
