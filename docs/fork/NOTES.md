# Рабочие заметки форка RAGFlow

Добавляй сюда проверенные команды, способы диагностики и особенности окружения, которые пригодятся в других задачах. Укажи, где выполнять команды и по какому результату проверить успех. Обновляй существующие записи по той же теме. Ссылайся на гайд, если процедура уже описана там. Используй плейсхолдеры для ключей и приватных адресов.

## Локальный dev-стенд в Docker Desktop

Запусти Docker Desktop на Mac с Apple Silicon. Для первого запуска и после каждого пуша в `dev` выполни из корня репозитория команду ниже.

```bash
bash tools/scripts/deploy-local-dev.sh
```

Скрипт берёт последний коммит `origin/dev` и при необходимости собирает его в отдельном каталоге. Если за время сборки появился новый коммит, скрипт подготовит его перед обновлением Compose-проекта `ragflow-dev`. После проверки API он выводит хеш запущенного коммита. Веб-интерфейс доступен только с Mac. [Открыть RAGFlow](http://127.0.0.1:8088)

Базовые настройки стенда находятся в `docker/docker-compose.dev.yml`. Дополнительные настройки можно хранить в локальном `docker/ragflow-logs/local-dev/compose.yml`. Для этого запуска скрипт подставляет тег образа выбранного коммита.

Скрипт применяет локальный `docker/ragflow-logs/local-dev/Dockerfile.patch`, если он подходит к Dockerfile выбранного коммита. На текущем стенде эта правка переводит загрузку пакетов Ubuntu на HTTPS и задаёт архитектуру образа с ресурсами.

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
