# Рабочие заметки форка RAGFlow

Добавляй сюда проверенные команды, способы диагностики и особенности окружения, которые пригодятся в других задачах. Укажи, где выполнять команды и по какому результату проверить успех. Обновляй существующие записи по той же теме. Ссылайся на гайд, если процедура уже описана там. Используй плейсхолдеры для ключей и приватных адресов.

## Локальная модель эмбеддингов через Ollama

Запусти Ollama на хосте. На macOS для этого подходит `open -a Ollama`. Скачай `all-minilm:22m` (~46 МБ).

```bash
ollama pull all-minilm:22m
```

Для RAGFlow в Docker на том же хосте найди контейнер и подставь его имя в `ragflow_container`. Запрос загрузит модель в память и при успехе выведет `384`.

```bash
docker ps --filter 'label=com.docker.compose.service=ragflow-cpu' --format '{{.Names}}'
ragflow_container='replace-with-container-name'
docker exec "$ragflow_container" curl -fsS \
  -H 'Content-Type: application/json' \
  -d '{"model":"all-minilm:22m","input":"RAGFlow embedding test"}' \
  http://host.docker.internal:11434/api/embed |
  jq -e '.embeddings[0] | length | select(. == 384)'
```

При первом подключении в **Model providers → Ollama** добавь `all-minilm:22m` с типом **Embedding**, укажи `http://host.docker.internal:11434` и оставь поле **API Key** пустым. Нажми **Verify**, затем **Save**.

Чтобы выгрузить модель, выполни команды на хосте. Имя `all-minilm:22m` должно исчезнуть из вывода `ollama ps`.

```bash
ollama stop all-minilm:22m
ollama ps
```

Следующий запрос на эмбеддинг автоматически загрузит модель снова.
