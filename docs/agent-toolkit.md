# Инструментарий продуктовой и архитектурной проработки

Дата установки: 2026-11-28. Все skills установлены на уровне проекта в `.agents/skills/`; глобальные настройки Codex и другие проекты не затрагивались.

## Источники и версии

| Набор | Источник | Закреплённая версия |
| --- | --- | --- |
| BMAD Core Tools и BMad Method | [bmad-code-org/BMAD-METHOD](https://github.com/bmad-code-org/BMAD-METHOD) | commit `e435a22574fe55722841086e5566420178b98df3`; оба модуля сообщают `6.13.0-next` |
| PM Skills Marketplace | [phuryn/pm-skills](https://github.com/phuryn/pm-skills) | commit `9af7bfd0bc47fdad43c2eaa7a43cd13918e7aaef` |
| Skills CLI | [vercel-labs/skills](https://github.com/vercel-labs/skills) | установленный CLI `1.9.1`; проектные источники и хеши файлов сохранены в `skills-lock.json` |

BMAD установлен официальным способом через Skills CLI из модульных каталогов `skills/core-tools` и `skills/method`, затем инициализирован официальным `bmad setup`. Установленная ветка BMAD — предварительная `6.13.0-next`; состав и поведение могут измениться до стабильного релиза. PM skills выбраны по реальным именам каталогов из исходного репозитория. Codex нативно поддерживает Marketplace plugins, но эта установка намеренно использует `.agents/skills/`, как требуется для локального обнаружения и ограничения scope.

В `skills-lock.json` записаны commit SHA и computed SHA-256 каждого из 53 установленных `SKILL.md`. BMAD setup создал `_bmad/config.toml`, `_bmad/scripts/`, записи модулей в `_bmad/` и `_bmad-output/`. Вопросов конфигурации setup не предложил; активная инициатива не создавалась.

## Установленные skills

### BMAD — основа процесса (28 skills)

Core Tools (12): `bmad`, `bmad-advanced-elicitation`, `bmad-brainstorming`, `bmad-customize`, `bmad-deep-recon`, `bmad-facilitate`, `bmad-forge-idea`, `bmad-ingest`, `bmad-party-mode`, `bmad-review`, `bmad-shard-pro`, `bmod-core-tools`.

BMad Method (16): `bmad-agent-analyst` (Business Analyst), `bmad-agent-pm` (Product Manager), `bmad-agent-ux-designer` (UX/UI Designer), `bmad-agent-architect` (System Architect), `bmad-agent-po` (Product Owner), `bmad-agent-dev`, `bmad-architecture`, `bmad-build`, `bmad-build-auto`, `bmad-code-review`, `bmad-project-context`, `bmad-qa-generate-e2e-tests`, `bmad-retrospective`, `bmad-ux`, `bmad-walkthrough`, `bmod-method`.

### PM Skills Marketplace — методики для Product Manager (25 skills)

- **Discovery и гипотезы:** `analyze-feature-requests`, `brainstorm-experiments-existing`, `brainstorm-ideas-existing`, `identify-assumptions-existing`, `interview-script`, `opportunity-solution-tree`, `prioritize-assumptions`, `prioritize-features`, `summarize-interview`.
- **Стратегия и видение:** `product-strategy`, `product-vision`, `value-proposition`, `swot-analysis`.
- **Customer research и существующий продукт:** `competitor-analysis`, `customer-journey-map`, `sentiment-analysis`, `survey-design`, `user-personas`, `user-segmentation`.
- **Планирование и критическая проверка:** `create-prd`, `job-stories`, `outcome-roadmap`, `prioritization-frameworks`, `strategy-red-team`, `user-stories`.

Не установлены Marketplace-пакеты для маркетинга, продаж, монетизации, pricing, go-to-market и роста. PM skills из других областей не являются зависимостями выбранных skills.

## Файлы и конфигурация

- `.agents/skills/<skill>/SKILL.md` — локальные инструкции и вспомогательные материалы. Установлено 53 skills; skills CLI зарегистрировал их как project scope для Codex.
- `skills-lock.json` — источники, закреплённые commits, пути skills, SHA-256 и режим копирования; используется для воспроизводимости и сверки.
- `_bmad/config.toml` — конфигурация BMAD проекта.
- `_bmad/core-tools/`, `_bmad/method/`, `_bmad/scripts/` — runtime и Python helper scripts BMAD.
- `_bmad/custom/` — зарезервированная область для будущих настроек; пользовательские настройки в ходе установки не создавались.
- `_bmad-output/` — целевое расположение будущих BMAD артефактов. Исследование, PRD, UX-документы и backlog при установке не создавались.

Runtime-зависимости: Node.js 20.12+, npm, Git и `uv`. В проверенной среде обнаружены Node.js `v24.18.0`, npm `12.0.2`, Git `2.44.0`, `uv 0.12.12`; Skills CLI — `1.9.1`. `uv` управляет запуском скриптов и при необходимости Python-интерпретатором. PM skills содержат инструкции Markdown и не потребовали сторонних исполняемых зависимостей.

## Установка, обновление и проверка

Установленные версии можно повторить командами ниже. `--copy` сохраняет локальные копии в `.agents/skills/`; полный SHA в URL фиксирует исходное состояние. Для Marketplace список `--skill` указывает только выбранные skills.

```powershell
npx --yes skills add https://github.com/bmad-code-org/BMAD-METHOD/tree/e435a22574fe55722841086e5566420178b98df3/skills/core-tools --skill '*' --agent codex --copy -y
npx --yes skills add https://github.com/bmad-code-org/BMAD-METHOD/tree/e435a22574fe55722841086e5566420178b98df3/skills/method --skill '*' --agent codex --copy -y

npx --yes skills add https://github.com/phuryn/pm-skills/tree/9af7bfd0bc47fdad43c2eaa7a43cd13918e7aaef/pm-product-discovery --skill analyze-feature-requests --skill brainstorm-experiments-existing --skill brainstorm-ideas-existing --skill identify-assumptions-existing --skill interview-script --skill opportunity-solution-tree --skill prioritize-assumptions --skill prioritize-features --skill summarize-interview --agent codex --copy -y
npx --yes skills add https://github.com/phuryn/pm-skills/tree/9af7bfd0bc47fdad43c2eaa7a43cd13918e7aaef/pm-product-strategy --skill product-strategy --skill product-vision --skill value-proposition --skill swot-analysis --agent codex --copy -y
npx --yes skills add https://github.com/phuryn/pm-skills/tree/9af7bfd0bc47fdad43c2eaa7a43cd13918e7aaef/pm-market-research --skill competitor-analysis --skill customer-journey-map --skill sentiment-analysis --skill survey-design --skill user-personas --skill user-segmentation --agent codex --copy -y
npx --yes skills add https://github.com/phuryn/pm-skills/tree/9af7bfd0bc47fdad43c2eaa7a43cd13918e7aaef/pm-execution --skill create-prd --skill job-stories --skill outcome-roadmap --skill prioritization-frameworks --skill strategy-red-team --skill user-stories --agent codex --copy -y
```

Чтобы обновить пакеты, сначала выберите новые commit SHA после проверки upstream. Замените SHA в тех же командах, добавьте `--force`, затем повторно выполните `bmad setup` для обновлённых BMAD-модулей. `npx skills update -p -y` сверяет установленные project skills; закреплённые source refs могут оставаться на старой версии, поэтому для обновления зафиксированного пакета используйте явную новую commit-ссылку и обновите lock. Не запускайте обновление BMAD без просмотра diff и нового отчёта security scanner.

Проверка установленного набора и BMAD:

```powershell
npx --yes skills list --json
uv run --no-cache .agents/skills/bmad/scripts/setup.py --project-root . --skill .agents/skills/bmad --root .agents/skills --status
```

Ожидаемый BMAD status: `current: true`, версии `6.13.0-next`, оба модуля project scope, `problems: []`. Для переинициализации после установки или обновления выполните тот же `setup.py`, убрав `--status`. Стандартный пользовательский путь — открыть проект в Codex и попросить навык `bmad` выполнить `bmad setup`.

## Совместимость с Codex

Codex обнаруживает локальные Agent Skills из `.agents/skills/`. Вызовите нужный skill по имени, например `$bmad-agent-pm`, или попросите Codex «использовать навык `bmad-agent-pm`». PM Marketplace заявляет, что его Claude-команды (`/discover`, `/strategy`, `/write-prd` и подобные) не исполняются как slash-команды Codex; используйте инструкции skills на естественном языке. Вспомогательные `uv run` скрипты BMAD требуют `uv`. Первичная проверка статуса BMAD может обращаться к upstream за данными версии.

Codex-сессия, которая была открыта до установки, могла не загрузить новые skills в текущий каталог подсказок. Если имя навыка не появляется/не активируется, откройте новую сессию Codex в корне проекта или перезапустите Codex. Глобальные настройки для этого не меняются.

### Вызов основных ролей

Используйте `$<skill-name>` в сообщении Codex либо прямо попросите применить skill:

```text
$bmad-agent-analyst — начни этап Business Analysis по запросу владельца продукта.
$bmad-agent-pm — продолжи как Product Manager после согласования Business Analysis.
$bmad-agent-ux-designer — проработай UX/UI после согласования продуктового направления.
$bmad-agent-architect — спроектируй архитектуру после согласования продукта и UX.
$bmad-agent-po — подготовь требования и handoff Product Owner после архитектурного этапа.
```

PM skill вызывается так же, например `$product-strategy`, `$interview-script`, `$create-prd`, `$strategy-red-team`. Установка не запускает эти роли и не начинает их работу.

## Проверка безопасности

- Все выбранные исходники были загружены по HTTPS через Skills CLI из указанных commit SHA. CLI создал `skills-lock.json`; установки выполнены копированием, без симлинков. Сканеры Skills CLI (Gen Agent Trust Hub, Socket, Snyk) запускались во время установки каждого набора.
- PM Marketplace: все 25 skills получили `Safe` в Gen Agent Trust Hub; Socket показал `0 alerts` на каждом; Snyk отметил два skills средним риском (`brainstorm-ideas-existing`, `competitor-analysis`), остальные — низким. Категории риска относятся к поведению инструкций и работе с внешним/пользовательским содержимым, не означают автоматически найденную уязвимость.
- BMAD: есть предупреждения сканеров — Snyk `Critical` для `bmad-party-mode` и `bmad-build-auto`; Gen `High Risk` для `bmad-agent-architect` и `bmad-agent-ux-designer`; `bmod-method` получил один Socket alert; несколько skills имеют `Med Risk` по Gen или Snyk. Сканеры объясняют часть предупреждений запуском Python helper scripts, обработкой внешних тикетов/диффов и автономными workflow. Перед активацией таких skills учитывайте, что инструкции выполняются с полномочиями Codex. `bmad-build-auto` не нужен для продуктового этапа и не входит в рекомендованный порядок.
- Статический осмотр установленных файлов подтвердил, что PM skills поставляют Markdown-инструкции без скриптов и бинарных зависимостей. BMAD поставляет Python helpers; setup/status читает и пишет конфигурацию BMAD, а некоторые доступные helpers умеют обращаться к GitHub за шаблонами/метаданными. Скрипты миграции могут удалять файлы только при отдельном режиме миграции; миграция не запускалась. Непосредственно в этой задаче сетевое обращение использовалось для получения официальных репозиториев и сверки версии.
- При setup созданы только BMAD runtime/config/output-каталоги и файлы установки skills. Продуктовый код и архитектура не менялись; исследование, PRD, UX-дизайн и backlog не создавались. Git commit не выполнялся.

## Рекомендуемый порядок применения

1. Владелец продукта задаёт цель и подтверждает границы этапа.
2. `bmad-agent-analyst` проводит Business Analysis. PM skills можно подключать для гипотез, интервью/JTBD, обратной связи и анализа существующих запросов.
3. `bmad-agent-pm` сводит продуктовую стратегию и vision, проверяет гипотезы, приоритизирует и оформляет PRD. Дополнительно применяются `product-strategy`, `product-vision`, `interview-script`, `prioritize-assumptions`, `create-prd`, `strategy-red-team` и другие по необходимости.
4. `bmad-agent-ux-designer` прорабатывает UX/UI после продуктового согласования.
5. Владелец продукта согласует результат UX до технической архитектуры.
6. `bmad-agent-architect` разрабатывает системную архитектуру на основе согласованных требований и UX.
7. `bmad-agent-po` преобразует согласованные требования в артефакты Product Owner и готовит handoff разработке.
8. Разработка начинается после этого handoff; BMAD предоставляет `bmad-agent-dev` и `bmad-build` для последующих этапов.

Marketplace — вспомогательная библиотека методик для Product Manager, а BMAD остаётся ведущим процессом и держателем переходов между ролями.
