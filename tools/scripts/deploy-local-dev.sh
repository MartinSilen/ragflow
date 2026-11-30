#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git -C "$(dirname "${BASH_SOURCE[0]}")" rev-parse --show-toplevel)"
cd "$repo_root"

docker_cmd=(docker --context desktop-linux)
"${docker_cmd[@]}" info --format '{{.ServerVersion}}' >/dev/null

runtime_dir="$repo_root/docker/ragflow-logs/local-dev"
mkdir -p "$runtime_dir"
lock_dir="$runtime_dir/deploy.lock"
if ! mkdir "$lock_dir" 2>/dev/null; then
    printf '%s\n' 'Локальный деплой уже запущен.' >&2
    exit 1
fi
build_dir=
trap 'if [[ -n "$build_dir" ]]; then rm -rf -- "$build_dir"; fi; rmdir "$lock_dir"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

latest_dev() {
    git ls-remote --exit-code origin refs/heads/dev
}

build_image() {
    local revision="$1" image="$2" source_dir local_patch
    local -a build_args
    if [[ -z "$build_dir" ]]; then
        build_dir="$(mktemp -d)"
    fi
    source_dir="$build_dir/$revision"
    if git cat-file -e "${revision}^{commit}" 2>/dev/null; then
        git clone --quiet --no-hardlinks --no-checkout "$repo_root" "$source_dir"
    else
        git init --quiet "$source_dir"
        git -C "$source_dir" fetch --quiet --depth=1 "$(git remote get-url origin)" "$revision"
    fi
    git -C "$source_dir" checkout --quiet --detach "$revision"

    if ! "${docker_cmd[@]}" image inspect infiniflow/github_action_runner:latest-arm64 >/dev/null 2>&1; then
        "${docker_cmd[@]}" pull --platform linux/arm64 infiniflow/github_action_runner:latest-arm64
    fi

    build_args=(--platform linux/arm64 --build-arg GOPROXY=https://proxy.golang.org,direct)
    local_patch="$runtime_dir/Dockerfile.patch"
    if [[ -f "$local_patch" ]]; then
        cp "$source_dir/Dockerfile" "$build_dir/Dockerfile"
        if (cd "$build_dir" && git apply "$local_patch"); then
            build_args+=(--file "$build_dir/Dockerfile" --secret id=ragflow_apt_ca,src=/etc/ssl/cert.pem)
        else
            printf '%s\n' 'Локальная правка устарела. Использую Dockerfile выбранного коммита.' >&2
        fi
    fi
    "${docker_cmd[@]}" build "${build_args[@]}" \
        --label "org.opencontainers.image.revision=$revision" \
        --tag "$image" "$source_dir"
}

while :; do
    remote_ref="$(latest_dev)"
    read -r revision branch <<< "$remote_ref"
    if [[ "$branch" != refs/heads/dev || ! "$revision" =~ ^[a-f0-9]{40}$ ]]; then
        printf '%s\n' 'Не удалось получить коммит origin/dev.' >&2
        exit 1
    fi

    image="ragflow:dev-${revision:0:12}"
    printf 'Обновление RAGFlow до %s\n' "$revision"
    image_revision="$("${docker_cmd[@]}" image inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$image" 2>/dev/null || true)"
    if [[ "$image_revision" != "$revision" ]]; then
        build_image "$revision" "$image"
    fi
    help_log="$runtime_dir/server-help.log"
    if ! "${docker_cmd[@]}" run --rm --entrypoint /ragflow/bin/ragflow_server "$image" --help >"$help_log" 2>&1; then
        printf 'Сервер в образе %s не запустился. Лог: %s\n' "$image" "$help_log" >&2
        exit 1
    fi

    current_ref="$(latest_dev)"
    if [[ "$current_ref" == "$remote_ref" ]]; then
        break
    fi
    printf '%s\n' 'В origin/dev появился новый коммит. Обновляю образ перед запуском.'
done

export COMPOSE_PROFILES=elasticsearch,cpu,metadata-mysql
compose=("${docker_cmd[@]}" compose --project-directory docker -p ragflow-dev
    -f docker/docker-compose.yml -f docker/docker-compose.dev.yml)
local_override="$runtime_dir/compose.yml"
if [[ -f "$local_override" ]]; then
    compose+=(-f "$local_override")
fi
printf 'services:\n  ragflow-cpu:\n    image: %s\n' "$image" |
    "${compose[@]}" -f - up -d

container_id="$("${docker_cmd[@]}" ps --quiet \
    --filter label=com.docker.compose.project=ragflow-dev \
    --filter label=com.docker.compose.service=ragflow-cpu)"
running_revision="$("${docker_cmd[@]}" inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$container_id")"
if [[ "$running_revision" != "$revision" ]]; then
    printf 'Запущенный коммит %s отличается от %s.\n' "$running_revision" "$revision" >&2
    exit 1
fi

url=http://127.0.0.1:8088
for ((attempt = 1; attempt <= 45; attempt++)); do
    if health="$(curl --noproxy '*' -fsS --max-time 3 "$url/api/v1/system/healthz" 2>/dev/null)" &&
        [[ "$health" =~ \"status\"[[:space:]]*:[[:space:]]*\"ok\" ]]; then
        printf 'RAGFlow %s работает на %s\n' "$revision" "$url"
        exit 0
    fi
    sleep 2
done
printf 'API не подтвердил готовность на %s.\n' "$url" >&2
exit 1
