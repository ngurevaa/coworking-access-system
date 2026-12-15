---
name: Coworking Access System
description: Лист согласования для входа, регистрации, кабинета и администрирования.
colors:
  bg: "#f5f1e7"
  surface: "#fffdf8"
  header: "#eee9da"
  selected: "#eee9d9"
  text: "#24281f"
  text-muted: "#5e5e50"
  border: "#d4cbb9"
  border-strong: "#897e67"
  primary: "#343d24"
  primary-hover: "#262f1a"
  primary-contrast: "#fffdf8"
  danger: "#942e38"
  danger-soft: "#f5e5e3"
  success: "#296049"
  success-soft: "#e6eee0"
  pending: "#79550e"
  focus-ring: "#79550e"
typography:
  body:
    fontFamily: "system-ui, sans-serif"
    fontSize: "16px"
    lineHeight: 1.5
  page-title:
    fontWeight: 650
    lineHeight: 1.08
    letterSpacing: "-0.04em"
  section-title:
    fontSize: "1.25rem"
    fontWeight: 650
    lineHeight: 1.2
  field-label:
    fontSize: "14px"
    fontWeight: 500
  status:
    fontSize: "0.875rem"
    fontWeight: 650
  button:
    fontWeight: 600
    lineHeight: 1
rounded:
  s: "3px"
  m: "5px"
spacing:
  stack: "16px"
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.primary-contrast}"
    typography: "{typography.button}"
    rounded: "{rounded.m}"
    padding: "0 20px"
  button-primary-hover:
    backgroundColor: "{colors.primary-hover}"
  button-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    typography: "{typography.button}"
    rounded: "{rounded.m}"
    padding: "0 20px"
  button-danger:
    backgroundColor: "{colors.danger-soft}"
    textColor: "{colors.danger}"
    typography: "{typography.button}"
    rounded: "{rounded.m}"
    padding: "0 20px"
  input:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.m}"
    padding: "0 14px"
  navigation:
    backgroundColor: "{colors.header}"
    textColor: "{colors.primary}"
  status-pending:
    textColor: "{colors.pending}"
    typography: "{typography.status}"
  status-approved:
    textColor: "{colors.success}"
    typography: "{typography.status}"
  status-rejected:
    textColor: "{colors.danger}"
    typography: "{typography.status}"
  account-section:
    backgroundColor: "{colors.surface}"
    padding: "18px 22px"
  request-row-selected:
    backgroundColor: "{colors.selected}"
    textColor: "{colors.text}"
    padding: "16px 22px"
---

# Design System: Coworking Access System

## Overview

**«Лист согласования»**

Очередь и детали выбранной заявки образуют один лист. Администратор видит имя, почту, текущую и запрашиваемую роли и статус. Действия по заявке находятся под её данными.

Вход, регистрация и кабинет используют те же бумажные поверхности, тонкие линии и оливковые кнопки. Заголовки обозначают экран или раздел, детали записи читаются по строкам.

- Тёплый фон, светлые панели и тонкие разделители.
- Текстовые статусы и системный шрифт с кириллицей.

## Colors

Оливковый `primary` выделяет основные действия и ссылки, `primary-hover` затемняет кнопку при наведении. Фон страниц берётся из `bg`, панели из `surface`, верхняя панель из `header`, выбранная строка из `selected`. Для текста используются `text` и `text-muted`. Для разделителей и рамок полей предусмотрены `border` и `border-strong`.

Ожидание обозначается янтарным `pending`, одобрение зелёным `success`, отклонение красным `danger`. Ошибки и подтверждения используют подложки `danger-soft` и `success-soft`. Янтарный `focus-ring` обозначает фокус обычных элементов.

## Typography

Системный стек `system-ui, sans-serif`. Основной текст — 16 px с межстрочным интервалом 1,5. Заголовок страницы — 650, от 1,75 до 3,625 rem. Заголовок раздела — 1,25 rem, имя в деталях заявки — от 1,375 до 1,875 rem. Подписи полей — 14 px, ошибки и подсказки под полями — 13 px. Статусы и метаданные — 0,875 rem. Для дат используются табличные цифры.

## Layout

Ширина общей области — до 1280 px, суммарные боковые поля меняются от 32 до 144 px. Вертикальный интервал между секциями — 16 px. На широком экране заголовок и форма входа или регистрации стоят рядом в области до 1032 px. Панель администрирования делит место между очередью и деталями в пропорции 1,12 к 0,88.

При ширине до 760 px форма размещается под заголовком в колонке до 480 px. В админке выбор строки открывает детали на месте очереди. Кнопка «К заявкам» возвращает к списку. До 430 px ссылки верхней панели переходят под название и кнопку выхода.

## Elevation & Depth

Панели выделяются цветом поверхности и рамкой толщиной 1 px. Тени применяются для фокуса полей и кнопок. Обычный фокус поля и кнопки — кольцо 4 px. У ошибочного поля и кнопки отклонения кольцо красное, 3 px. Ссылки и строки очереди используют янтарный контур 2 px.

## Shapes

Панели и строки имеют прямые углы. У кнопок и полей скругление 5 px, у переключателя видимости пароля — 3 px.

## Components

- **Кнопки.** `UiButton` использует минимальную высоту 48 px и горизонтальные поля 20 px. Основная кнопка оливковая, вторичная светлая с рамкой, кнопка отклонения красная на светло-красном фоне. Заблокированная кнопка приглушается, при загрузке рядом с текстом появляется индикатор.
- **Поля.** `UiInput` связывает подпись и сообщение с полем. Высота поля от 48 px, обычная рамка тёпло-серая, при ошибке красная. `UiPasswordInput` добавляет кнопку «Показать» или «Скрыть» высотой 44 px внутри поля справа.
- **Навигация.** Верхняя панель содержит название, доступные ссылки и выход. Текущая ссылка подчёркнута. В админке нажатая кнопка раздела отмечается янтарной линией толщиной 2 px.
- **Статусы.** Состояние заявки обозначается короткой подписью цветом статуса. Роль пользователя выводится тем же шрифтом основным цветом.
- **Секции кабинета.** Светлая панель с рамкой и полями 18 × 22 px объединяет данные учётной записи или состояние заявки.
- **Очередь заявок.** В строке имя и почта стоят рядом со статусом и датой, выбор обозначается заливкой и `aria-pressed`. В деталях названия и значения идут по строкам, разделённым тонкими линиями. Кнопки решения доступны у заявки на рассмотрении.
