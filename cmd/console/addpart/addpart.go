package addpart

import (
	"flag"
	"fmt"
	"log"
	"net/url"
	"pcbuilder/internal/browser"
	"pcbuilder/internal/database"
	"regexp"
	"strconv"
	"strings"

	"github.com/chromedp/chromedp"
)

func CommandLine(args []string) error {
	flagSet := flag.NewFlagSet("add", flag.ExitOnError)
	flagSet.Usage = func() {
		fmt.Println("pcbuild add <url>")
		flagSet.PrintDefaults()
	}
	flagSet.Parse(args)
	if flagSet.NArg() < 1 {
		log.Fatal("please specify an url")
	}

	url, err := url.Parse(flagSet.Arg(0))
	if err != nil {
		log.Fatal("invalid url: ", err)
	}

	err = database.Connect()
	if err != nil {
		return fmt.Errorf("error connecting to database: %s", err)
	}
	defer database.Close()

	switch url.Hostname() {
	case "www.dns-shop.ru":
		err = parseDnsUrl(url)
		if err != nil {
			return fmt.Errorf("error adding dns part: %s", err)
		}
	default:
		log.Fatal("unknown hostname: ", url.Hostname())
	}

	return nil
}

func parseDnsUrl(url *url.URL) error {
	ctx, cancel := browser.GetChromedpContext()
	defer cancel()

	var titleHtml, priceHtml string
	err := chromedp.Run(
		ctx,
		chromedp.Navigate(url.String()),
		chromedp.TextContent(".product-card-top__title", &titleHtml),
		chromedp.TextContent(".product-buy__price", &priceHtml),
	)
	if err != nil {
		return fmt.Errorf("error running chromedp: %s", err)
	}

	titleRe := regexp.MustCompile(`(?P<type>\w+) (?P<brand>\w+) (?P<name>.+)`)
	titleGroups := titleRe.FindStringSubmatch(titleHtml)
	if titleGroups == nil {
		log.Fatal("product title doesn't match the regex: ", titleHtml)
	}
	brandName := titleGroups[2]
	restName := titleGroups[3]

	priceHtml = strings.ReplaceAll(priceHtml, "₽", "")
	priceHtml = strings.ReplaceAll(priceHtml, " ", "")
	priceHtml = strings.ReplaceAll(priceHtml, "\u00a0", "")
	price, err := strconv.Atoi(priceHtml)
	if err != nil {
		log.Fatalf("error converting price: %s", err)
	}

	shop,err := database.GetShopByName("ДНС")
	if err != nil {
		return fmt.Errorf("error getting shop for ДНС: %s", err)
	}

	typeName := titleGroups[1]
	switch strings.ToLower(typeName) {
	case "процессор":
		err = addCpu(shop.Id, brandName, restName, url.String(), price)
		if err != nil {
			return fmt.Errorf("error adding cpu: %s", err)
		}
	default:
		log.Fatalf("unknown part type: %s", typeName)
	}

	return nil
}

func addCpu(shopId int64, brandName, name, url string, price int) error {
	brand, err := database.GetBrandByName(brandName)
	if err != nil {
		return fmt.Errorf("error getting brand: %s", err)
	}
	if brand == nil {
		log.Fatalf("unknown brand: %s", brandName)
	}

	_, err = database.AddCpu(shopId, brand.Id, name, url, price)
	if err != nil {
		return fmt.Errorf("error adding cpu: %s", err)
	}

	log.Printf("added a new cpu: %s %s, %d rub. in %s")
	return nil
}
