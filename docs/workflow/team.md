# Команда RouteCraft MVP

Проектные профили находятся в `.codex/agents/`. Основная сессия ведёт оркестрацию. Профиль `orchestrator` описывает эту роль для передачи процесса.

| Профиль | Модель | Reasoning effort |
|---|---|---|
| `orchestrator` | `gpt-6.2-sol` | `medium` |
| `product-manager` | `gpt-6.2-astra` | `high` |
| `ux-designer` | `gpt-6.2-astra` | `high` |
| `hld-architect` | `gpt-6.2-astra` | `xhigh` |
| `lld-architect` | `gpt-6.2-astra` | `xhigh` |
| `lead-developer` | `gpt-6.2-sol` | `high` |
| `backend-developer` | `gpt-6.2-sol` | `medium` |
| `frontend-developer` | `gpt-6.2-sol` | `medium` |
| `code-reviewer` | `gpt-6.2-astra` | `high` |
| `qa-engineer` | `gpt-6.2-sol` | `medium` |
| `codebase-explorer` | `gpt-6-luna` | `high` |
| `technical-writer` | `gpt-6.1-terra` | `medium` |

Локальный каталог текущей учётной записи, обновлённый 28 ноября 2026, содержит все четыре модели и запрошенные уровни. Версия клиента каталога — 0.171.0. Установленный отдельно CLI сообщает 0.169.0. Каталог подтверждает наличие настроек, а запуск субагента проверяет их доступность в рабочей сессии.

Проектные TOML задают модель, уровень, роль, скиллы и ожидаемые артефакты. При запуске через инструмент текущей сессии передавайте субагенту его профиль и задавайте модель и уровень явно. Используйте справку codebase-explorer перед этапами, которым нужен аудит текущей реализации. [Документация Codex](https://learn.chatgpt.com/docs/agent-configuration/subagents)

Запуски в текущей сессии: `codebase-explorer` с `gpt-6-luna/high` вернул [справку о PoC](../discovery/poc-baseline.md). `product-manager` запущен с `gpt-6.2-astra/high`. Текущий инструмент запуска принимает модель и уровень явно. Инструкции проектного TOML переданы агентам для чтения, автоматическая привязка TOML к запуску этим инструментом не заявлена.

Проверка `codex debug models` в отдельно установленном CLI 0.169.0 вывела `gpt-6-luna` и `gpt-6.1-terra`, но не вывела линейку 6.2. Для работы именно в этом CLI сначала проверьте актуальный каталог клиента. Если 6.2 там по-прежнему отсутствует, кандидат на согласование для Astra-ролей — `gpt-6-astra`, для Sol-ролей — `gpt-6.1-sol`. Проектные профили сохраняют запрошенные модели.
