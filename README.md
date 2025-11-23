# Text Window Generator

Fyne (GUIツールキット) を使用して、シンプルなテキストを表示するウィンドウを作成するGoアプリケーションです。

## 概要

[cite\_start]このプロジェクトは、**Go言語およびGUIライブラリ（Fyne）の個人的な学習を目的**として作成されました [cite: 1]。
起動するとウィンドウが立ち上がり、指定されたテキストが中央に表示されます。

## 動作環境

  * [cite\_start]Go 1.19 以上 [cite: 1]
  * [cite\_start]Fyne v2 [cite: 1, 3]

## 開発・実行方法

### 1\. 依存関係の解決

```bash
go mod tidy
```

### 2\. ローカルでの実行

```bash
go run .
```

## ビルド (Windows向け exe化)

Linux環境 (またはWSL/macOS等) からWindows向けの実行ファイル (`.exe`) をクロスコンパイルする場合は、以下のコマンドを使用してください。
※ 事前に `mingw-w64` 等のクロスコンパイラのインストールが必要です。

```bash
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc CGO_LDFLAGS='' go build -ldflags "-H=windowsgui" -o text_window_generator.exe .
```

  * **注意**: FyneはCGOを使用するため、クロスコンパイルにはCコンパイラ (`CC` 環境変数での指定) が必須です。
  * `-ldflags "-H=windowsgui"`: 実行時にコマンドプロンプトのウィンドウが出ないようにするためのオプションです。

## ライセンス
MIT
