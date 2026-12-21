# Выбор OpenAI или OpenRouter для Responses API

## Why

[PRD-92](https://linear.app/po-sostavu/issue/PRD-92). Для анализа на разных стендах нужен выбор провайдера без изменения портов приложения. Сейчас и API, и команда выкладки отклоняют OpenRouter.

## What Changes

Добавляем openrouter с идентификатором вида openai/gpt-6-luna. Сохраняем прямой OpenAI и прежний формат имён. Проверяем соответствие провайдера и адреса до запуска.

## Capabilities

### New Capabilities

- `openrouter-responses` — Выбор OpenAI или OpenRouter для Responses API

### Modified Capabilities

Нет.

## Impact

Серверная конфигурация, адаптер Responses API, обработчик выкладки и документация. Публичный контракт и схема БД сохраняются.
