# Text Tally

**[Попробовать демо](https://mainstarkov.github.io/portfolio/play/?project=go-text-tally)**

Подсчитывает число строк, слов и символов в локальном UTF-8-файле.

[Открыть демо](https://mainstarkov.github.io/go-text-tally/)

## Возможности

- Считает символы как кодовые точки Unicode.
- Разделяет слова по пробельным символам.
- Проверяет, что входной файл закодирован в UTF-8.

## Скачать и запустить

**Требования.** Go 1.22+. Достаточно стандартной библиотеки.

Скачайте [ZIP исходников](https://github.com/mainstarkov/go-text-tally/archive/refs/heads/main.zip) и откройте папку `go-text-tally-main` **или** клонируйте репозиторий:

```sh
git clone https://github.com/mainstarkov/go-text-tally.git
cd go-text-tally
```

Выполните в этой папке:

```sh
go run . README.md
```

Команды выполняются в терминале. Проект не запускает HTTP-сервер.

## Проверить работу

Команда выведет `lines=… words=… characters=…`. Чтобы проверить кириллицу, передайте свой UTF-8-файл.

## Как устроено

`main.go` считывает файл и выводит три счётчика.
