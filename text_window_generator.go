package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	//"fyne.com/fyne/v2/theme"
)

func main() {
	a := app.New()
	w := a.NewWindow("Fyne Text Window")


	textContent := `
表示したいテキスト 1
表示したいテキスト 2
表示したいテキスト 3
表示したいテキスト 4
表示したいテキスト 5
`
	label := widget.NewLabel(textContent)
	label.TextStyle = fyne.TextStyle{Monospace: true}

	centeredContent := container.NewCenter(label)

	w.Resize(fyne.NewSize(400, 300))

	w.SetContent(centeredContent)
	w.ShowAndRun()
}