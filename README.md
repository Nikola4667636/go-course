# Go Engineering — индивидуальный курс

Go, Backend, системное программирование и безопасность. 21 лекция, 63 практических задания, 21 лабораторная, 21 запускаемый пример. Сложность заданий сохранена; никаких баллов, формальной сдачи, обязательных отчётов или GitHub.

## Как начать

1. Открой папку курса в VS Code с Codex. Используй Go 1.23+ (поддерживаемую версию).
2. Выполни `make check` или `go test ./...` и `go vet ./...` — это локальная проверка примеров.
3. Пройди [диагностику](DIAGNOSTIC.md) с агентом или начни с первой темы.
4. Читай `LECTURE.md`, запускай пример (`go run ./examples/A-01`), выполняй `PRACTICE.md`, затем `LAB.md`. Код пиши в `work/<ID>/`.
5. Когда нужна помощь, попроси объяснение; когда код готов — попроси агента проверить его. Если тема не закрепилась, повтори эксперимент или сделай `CHECKPOINT.md`.

[Работа с агентом](docs/AGENT_USAGE.md) · [План занятий](SCHEDULE.md) · [Прогресс](PROGRESS.md) · [Источники](SOURCES.md) · [Переход с v2](docs/UPGRADE.md)

## Ритм

3–4 часа Go в неделю плюс около 2 часов Linux API; одна тема за 1–2 недели или дольше. Сначала понятное объяснение, затем эксперимент, самостоятельное решение и разбор ошибок. В тяжёлую неделю просто продолжи с места остановки. Контрольные задания и задачи в `exams/` — по желанию, для закрепления, а не для оценок.

Учебные примеры и стенды — локальные. Не используй чужие системы, production и реальные секреты. Внешние зависимости понадобятся в поздних темах; подключай их осознанно.

## Оглавление
- [01. Типы, управление потоком и декомпозиция](lessons/A-01/LECTURE.md) — [практика](lessons/A-01/PRACTICE.md) · [ЛР](lessons/A-01/LAB.md)
- [02. Массивы, слайсы, строки и владение данными](lessons/A-02/LECTURE.md) — [практика](lessons/A-02/PRACTICE.md) · [ЛР](lessons/A-02/LAB.md)
- [03. Map, структуры данных и сложность](lessons/A-03/LECTURE.md) — [практика](lessons/A-03/PRACTICE.md) · [ЛР](lessons/A-03/LAB.md)
- [04. Указатели, методы, структуры и память](lessons/A-04/LECTURE.md) — [практика](lessons/A-04/PRACTICE.md) · [ЛР](lessons/A-04/LAB.md)
- [05. Интерфейсы, функции, композиция и generics](lessons/A-05/LECTURE.md) — [практика](lessons/A-05/PRACTICE.md) · [ЛР](lessons/A-05/LAB.md)
- [06. Ошибки, ресурсы, io и файловый ввод-вывод](lessons/A-06/LECTURE.md) — [практика](lessons/A-06/PRACTICE.md) · [ЛР](lessons/A-06/LAB.md)
- [07. Тестирование, модули, отладка и качество](lessons/A-07/LECTURE.md) — [практика](lessons/A-07/PRACTICE.md) · [ЛР](lessons/A-07/LAB.md)
- [08. Горутины, модель памяти и синхронизация](lessons/B-08/LECTURE.md) — [практика](lessons/B-08/PRACTICE.md) · [ЛР](lessons/B-08/LAB.md)
- [09. Каналы, select, context и время](lessons/B-09/LECTURE.md) — [практика](lessons/B-09/PRACTICE.md) · [ЛР](lessons/B-09/LAB.md)
- [10. Worker pool, дедупликация и управление нагрузкой](lessons/B-10/LECTURE.md) — [практика](lessons/B-10/PRACTICE.md) · [ЛР](lessons/B-10/LAB.md)
- [11. HTTP, JSON и контракты API](lessons/C-11/LECTURE.md) — [практика](lessons/C-11/PRACTICE.md) · [ЛР](lessons/C-11/LAB.md)
- [12. Архитектура, SOLID и паттерны Go](lessons/C-12/LECTURE.md) — [практика](lessons/C-12/PRACTICE.md) · [ЛР](lessons/C-12/LAB.md)
- [13. PostgreSQL: схема, pgx, миграции и индексы](lessons/C-13/LECTURE.md) — [практика](lessons/C-13/PRACTICE.md) · [ЛР](lessons/C-13/LAB.md)
- [14. Транзакции, MVCC и конкурентные изменения](lessons/C-14/LECTURE.md) — [практика](lessons/C-14/PRACTICE.md) · [ЛР](lessons/C-14/LAB.md)
- [15. Синхронные вызовы, HTTP client и gRPC](lessons/D-15/LECTURE.md) — [практика](lessons/D-15/PRACTICE.md) · [ЛР](lessons/D-15/LAB.md)
- [16. События, Kafka и гарантии доставки](lessons/D-16/LECTURE.md) — [практика](lessons/D-16/PRACTICE.md) · [ЛР](lessons/D-16/LAB.md)
- [17. Outbox, saga, circuit breaker и согласованность](lessons/D-17/LECTURE.md) — [практика](lessons/D-17/PRACTICE.md) · [ЛР](lessons/D-17/LAB.md)
- [18. Наблюдаемость, профилирование и диагностика](lessons/D-18/LECTURE.md) — [практика](lessons/D-18/PRACTICE.md) · [ЛР](lessons/D-18/LAB.md)
- [19. Кеширование и realtime](lessons/D-19/LECTURE.md) — [практика](lessons/D-19/PRACTICE.md) · [ЛР](lessons/D-19/LAB.md)
- [20. Безопасность Go-приложений и threat modeling](lessons/E-20/LECTURE.md) — [практика](lessons/E-20/PRACTICE.md) · [ЛР](lessons/E-20/LAB.md)
- [21. AST, статический анализ и собственный SAST](lessons/E-21/LECTURE.md) — [практика](lessons/E-21/PRACTICE.md) · [ЛР](lessons/E-21/LAB.md)

## Сквозной проект
[ScanHub](CAPSTONE.md) — сервис управления учебными сканированиями; локальный симулятор, не сканер внешних целей.
