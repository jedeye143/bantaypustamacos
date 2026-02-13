package notification

import (
	"image/color"
	"os"
	"path/filepath"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

var (
	activeNotification fyne.Window
	notificationMu    sync.Mutex
)

// ShowBlockNotification displays the blocked site alert.
// It ensures the window pops up in front of browsers and has pitch-black text.
func ShowBlockNotification(app fyne.App, domain string) {
	notificationMu.Lock()
	if activeNotification != nil {
		notificationMu.Unlock()
		return // Already showing one, don't spam
	}
	notificationMu.Unlock()

	// Create and show window directly (Fyne handles thread safety for Window creation)
	w := app.NewWindow("BANTAY PUSTA: ACCESS BLOCKED")
	
	notificationMu.Lock()
		activeNotification = w
		notificationMu.Unlock()

		w.SetFixedSize(true)
		w.Resize(fyne.NewSize(700, 480)) // Slightly larger for better spacing
		w.CenterOnScreen()

		// 1. Force Always-on-Top (Topmost)
		type topmoster interface {
			SetTopmost(bool)
		}
		if dw, ok := w.(topmoster); ok {
			dw.SetTopmost(true)
		}

		// === THEME PALETTE (Revised White/Black) ===
		bgWhite := color.White
		alertRed := color.NRGBA{R: 220, G: 38, B: 38, A: 255}      // Red 600
		textBlack := color.Black
		textGray := color.NRGBA{R: 80, G: 80, B: 80, A: 255}
		cardBg := color.NRGBA{R: 240, G: 240, B: 240, A: 255}      // Light Gray
		primaryBlue := color.NRGBA{R: 0, G: 123, B: 255, A: 255}   // Bantay Pusta Blue

		// Background
		background := canvas.NewRectangle(bgWhite)

		// --- Left Column: Logo Visuals ---
		var visual fyne.CanvasObject
		
		// Try to load the specific logo
		// Check both absolute and relative paths just in case
		logoPaths := []string{
			filepath.Join("img", "Bantay-pusta.png"),
			filepath.Join(".", "img", "Bantay-pusta.png"),
			"C:\\Users\\user\\Desktop\\macOS\\nts-rgph-desktop\\img\\Bantay-pusta.png",
		}
		
		var loadedImg *canvas.Image
		for _, p := range logoPaths {
			if _, err := os.Stat(p); err == nil {
				loadedImg = canvas.NewImageFromFile(p)
				loadedImg.FillMode = canvas.ImageFillContain
				loadedImg.SetMinSize(fyne.NewSize(220, 220))
				break
			}
		}

		if loadedImg != nil {
			visual = loadedImg
		} else {
			// Fallback
			shieldText := canvas.NewText("🛡️", alertRed)
			shieldText.TextSize = 96
			shieldText.Alignment = fyne.TextAlignCenter
			visual = container.NewCenter(shieldText)
		}

		appTitle := canvas.NewText("BLOCKED", primaryBlue)
		appTitle.TextStyle = fyne.TextStyle{Bold: true}
		appTitle.TextSize = 32
		appTitle.Alignment = fyne.TextAlignCenter

		appSub := canvas.NewText("BY BANTAY PUSTA", primaryBlue)
		appSub.TextSize = 14
		appSub.TextStyle = fyne.TextStyle{Bold: true}
		appSub.Alignment = fyne.TextAlignCenter

		leftContent := container.NewVBox(
			layout.NewSpacer(),
			container.NewCenter(visual),
			appTitle,
			appSub,
			layout.NewSpacer(),
		)

		// --- Right Column: Details & Action ---
		
		// Header
		headline := canvas.NewText("ACCESS DENIED", alertRed)
		headline.TextStyle = fyne.TextStyle{Bold: true}
		headline.TextSize = 28
		
		subHeadline := canvas.NewText("This website is blocked to protect your recovery.", textBlack)
		subHeadline.TextSize = 14
		subHeadline.TextStyle = fyne.TextStyle{Bold: true}

		subHeadline2 := canvas.NewText("Stay strong and focus on your progress!", textBlack)
		subHeadline2.TextSize = 12
		
		headerBlock := container.NewVBox(headline, layout.NewSpacer(), subHeadline, subHeadline2)

		// Domain Card
		domainLabel := canvas.NewText("Blocked Domain:", textGray)
		domainLabel.TextSize = 10
		
		domainValText := canvas.NewText(domain, textBlack)
		domainValText.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}
		domainValText.TextSize = 18
		domainValText.Alignment = fyne.TextAlignCenter
		
		domainCardBg := canvas.NewRectangle(cardBg)
		domainCardBg.StrokeColor = color.NRGBA{R: 200, G: 200, B: 200, A: 255}
		domainCardBg.StrokeWidth = 1
		
		domainCard := container.NewStack(
			domainCardBg,
			container.NewPadded(container.NewVBox(
				container.NewCenter(domainLabel),
				domainValText,
			)),
		)

		// Guidance List
		tipsLabel := canvas.NewText("💡 Recovery Guidance", primaryBlue)
		tipsLabel.TextSize = 12
		tipsLabel.TextStyle = fyne.TextStyle{Bold: true}

		tip1 := canvas.NewText("• Pause: Take 5 slow, deep breaths.", textBlack)
		tip2 := canvas.NewText("• Connect: Call a trusted friend now.", textBlack)
		tip3 := canvas.NewText("• Move: Step away from the screen.", textBlack)
		tip1.TextSize = 13
		tip2.TextSize = 13
		tip3.TextSize = 13

		tipsBlock := container.NewVBox(
			widget.NewSeparator(),
			tipsLabel,
			tip1, 
			tip2, 
			tip3,
			layout.NewSpacer(),
		)

		// Action Button
		closeBtn := widget.NewButton("I Agree to Stay Safe", func() {
			w.Close()
		})
		// We want a blue button. HighImportance usually gives Primary Color (Blue)
		closeBtn.Importance = widget.HighImportance

		w.SetOnClosed(func() {
			notificationMu.Lock()
			activeNotification = nil
			notificationMu.Unlock()
		})

		rightContent := container.NewVBox(
			layout.NewSpacer(),
			headerBlock,
			layout.NewSpacer(),
			domainCard,
			layout.NewSpacer(),
			tipsBlock,
			closeBtn,
			layout.NewSpacer(),
		)
		
		mainLayout := container.NewGridWithColumns(2,
			container.NewPadded(leftContent),
			container.NewPadded(rightContent),
		)

		w.SetContent(container.NewStack(background, mainLayout))
		
		// Pure Visibility
		w.Show()
		w.RequestFocus()
		
		// Single delayed focus boost for Windows
		go func() {
			time.Sleep(250 * time.Millisecond)
			w.RequestFocus()
		}()
}
