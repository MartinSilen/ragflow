# Рабочие заметки форка RAGFlow

Добавляй сюда проверенные команды, способы диагностики и особенности окружения, которые пригодятся в других задачах. Укажи, где выполнять команды и по какому результату проверить успех. Обновляй существующие записи по той же теме. Ссылайся на гайд, если процедура уже описана там. Используй плейсхолдеры для ключей и приватных адресов.

## Локальный dev-стенд в Docker Desktop

Запусти Docker Desktop на Mac и выполняй команды из корня репозитория. Для стенда нужен уже собранный локальный образ. Чтобы собрать образ из другой ревизии, следуй [гайду по сборке](../develop/build_docker_image.mdx) и укажи полученный тег в поле `image`.

Если локального файла `docker/ragflow-logs/local-dev/compose.yml` ещё нет, создай его с таким содержимым. RAGFlow будет доступен по адресу `127.0.0.1:8088`, а порты зависимостей останутся внутри сети Compose.

```yaml
services:
  ragflow-cpu:
    image: ragflow:dev-671952b5a
    environment:
      RAGFLOW_DEV_MODE: "true"
    ports: !override
      - "127.0.0.1:8088:80"
  es01:
    ports: !reset []
    mem_limit: 3g
    environment:
      ES_JAVA_OPTS: "-Xms1g -Xmx1g"
  mysql:
    ports: !reset []
  minio:
    ports: !reset []
  kvrocks:
    ports: !reset []
  nats:
    ports: !reset []
```

```bash
COMPOSE_PROFILES=elasticsearch,cpu,metadata-mysql \
docker --context desktop-linux compose --project-directory docker \
  -p ragflow-dev \
  -f docker/docker-compose.yml \
  -f docker/ragflow-logs/local-dev/compose.yml \
  up -d
```

После запуска проверь API командой ниже. Когда ответ содержит `"status":"ok"`, открой [интерфейс RAGFlow](http://127.0.0.1:8088).

```bash
curl --noproxy '*' -fsS http://127.0.0.1:8088/api/v1/system/healthz
```

## Вход в админ-панель

1. На локальном dev-стенде открой [админ-панель RAGFlow](http://127.0.0.1:8088/admin). Для другого стенда добавь `/admin` к адресу веб-интерфейса.
2. Введи email и пароль суперпользователя. RAGFlow создаёт первый аккаунт с email `admin@ragflow.io`, если на момент первого запуска не был задан `DEFAULT_SUPERUSER_EMAIL`. Начальный пароль берётся из `DEFAULT_SUPERUSER_PASSWORD`, затем из `ADMIN_DEFAULT_PASSWORD` (для Docker Compose проверь настройки `docker/.env`, действовавшие при первом запуске).
3. Если обе переменные пароля при первом запуске были пусты, RAGFlow записал сгенерированный пароль в `logs/admin_bootstrap_password.txt`. В Docker Compose этот файл находится на хосте в `docker/ragflow-logs/admin_bootstrap_password.txt`. Для существующего аккаунта используй его действующий пароль, поскольку изменение переменных окружения действует только при создании аккаунта.
4. После входа открой **Диагностика вопросов → Выдача API**, выбери запрос и нажми **Посмотреть чанки**. Для этой вкладки нужен образ из ревизии `dev`, которая содержит коммит слияния `df5c3f5fe`. Список заполняется после новых вызовов API поиска.

Подробнее о первичной настройке см. [Before You Begin](../administrator/management/admin_ui/before_you_begin.md#initial-administrator-account).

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
