package main

import (
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/faiface/beep"
	"github.com/faiface/beep/speaker"
	"github.com/faiface/beep/wav"
)

func main() {
	myApp := app.New()

	if drv, ok := fyne.CurrentApp().Driver().(desktop.Driver); ok {
		splash := drv.CreateSplashWindow()

		splash.SetFixedSize(true)
		splash.CenterOnScreen()
		splash.Resize(fyne.NewSize(400, 300))

		image := canvas.NewImageFromFile("image.png")
		image.FillMode = canvas.ImageFillContain

		splash.SetContent(image)

		splash.Show()

		soundDone := make(chan int)

		go func() {
			playSound(soundDone)
		}()

		go func() {
			time.Sleep(3 * time.Second)
			<-soundDone
			splash.Close()
		}()
		splash.Show()
	}

	myApp.Run()
}

func playSound(soundDone chan int) {
	f, _ := os.Open("sound.wav")
	// aggressively ignore errors
	defer f.Close()

	stream, format, _ := wav.Decode(f)
	// aggressively ignore errors
	defer stream.Close()

	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))
	// aggressively ignore errors

	done := make(chan bool)
	speaker.Play(beep.Seq(stream, beep.Callback(func() {
		done <- true
	})))

	<-done

	soundDone <- 1
}
