# Состояние работы над MVP

Обновлено 28 ноября 2026. Переход к следующему этапу требует согласования владельца продукта. Новые решения фиксируются здесь или в соответствующем артефакте со ссылкой отсюда.

| Этап | Состояние | Исполнитель и скиллы | Артефакты и следующий шаг |
|---|---|---|---|
| Product Management | WAITING_FOR_OWNER | Product Manager, `bmad-agent-pm`, `create-prd` | [PRD](../product/PRD-RouteCraft.md). Владелец согласует объём и обязательные критерии перед запуском UX. |
| UX/UI Design | NOT_STARTED | UX Designer, `bmad-agent-ux-designer`, `bmad-ux` | `docs/ux/`. После утверждения PRD согласовать пользовательские сценарии и экраны. |
| High-Level Design | NOT_STARTED | HLD Architect, `bmad-agent-architect`, `bmad-architecture` | `docs/architecture/hld/`, `docs/architecture/adr/`. После согласования UX представить архитектуру, C4, альтернативы и ADR. |
| Low-Level Design | NOT_STARTED | Отдельный LLD Architect, `bmad-agent-architect`, `bmad-architecture` | `docs/architecture/lld/`, `docs/implementation/`. После согласования HLD подготовить контракты, тестовую стратегию и план реализации. |
| MVP Implementation | NOT_STARTED | Lead Developer, `bmad-agent-dev`, `bmad-build`, затем независимые Code Reviewer и QA Engineer | Код и `docs/implementation/`. После согласования LLD реализовать, проверить реальный трафик и представить приёмку. |

[План](mvp-execplan.md) · [Состав команды](team.md)

## Решения на согласование

Рекомендация Product Manager — одна клиентская сеть и одна VLESS-подписка, Tailscale Exit Node, direct и блокировка, штатный APK для OpenWrt 25.12.6 x86_64, CLI-мастер и CLI/UCI, Split DNS и одно управляемое расписание. Приёмка охватывает классическую и однорукую топологии на уже работающей базовой сети. LuCI, несколько источников и подписок предложены для следующего выпуска.

В PRD перечислены Q-01–Q-07. Для перехода к UX нужно согласовать аудиторию и порог самостоятельной установки, обязательность LuCI, количество сетей и подписок, матрицу поддержки, режимы проверки узлов и границу ответственности за DHCP. Семантика гостевого default остаётся вопросом следующего выпуска, если гостевая сеть вне MVP.

Входы этапа — [конспект интервью](../discovery/2026-11-28-customer-brief.md) и [подтверждённое состояние PoC](../discovery/poc-baseline.md). Решений владельца по предложенному объёму пока нет.
