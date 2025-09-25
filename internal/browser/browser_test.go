package browser

import (
	"regexp"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
)

func TestGetsCorrectHtml(t *testing.T) {
	titleRe := regexp.MustCompile(`^(?P<type>\pL+) (?P<brand>\pL+) (?P<name>.+)$`)

	// opts := append(
	// 	chromedp.DefaultExecAllocatorOptions[:],
	// 	// https://stackoverflow.com/questions/53039551/selenium-webdriver-modifying-navigator-webdriver-flag-to-prevent-selenium-detec
	// 	// allows to bypass the dns-shop.ru firewall
	// 	chromedp.Flag("disable-blink-features", "AutomationControlled"),
	// )

	ctx, cancel := GetChromedpContext()
	defer cancel()

	var titleHtml string
	err := chromedp.Run(
		ctx,
		chromedp.Navigate("https://www.dns-shop.ru/product/2e034082fd08ed20/processor-amd-ryzen-threadripper-pro-5995wx-oem/"),
		chromedp.TextContent(".product-card-top__title", &titleHtml),
	)
	if err != nil {
		t.Fatalf("error running chromedp: %s", err)
	}

	groups := titleRe.FindStringSubmatch(titleHtml)
	if groups == nil {
		t.Fatalf(`title "%s" doesn't match the regex "%s"`, titleHtml, titleRe.String())
	}

	const typeWant = "процессор"
	typeGot := groups[1]
	if strings.ToLower(typeGot) != typeWant {
		t.Errorf("type = %s; want %s", typeGot, typeWant)
	}

	const brandWant = "amd"
	brandGot := groups[2]
	if strings.ToLower(brandGot) != brandWant {
		t.Errorf("brand = %s; want %s", brandGot, brandWant)
	}

	const wantToContain = "Threadripper"
	name := groups[3]
	if !strings.Contains(name, wantToContain) {
		t.Errorf(`want "%s" to contain "%s"`, name, wantToContain)
	}
}
