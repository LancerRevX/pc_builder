package addpart

import (
	"flag"
	"fmt"
	"log"
	"net/url"
	"pcbuild/internal/browser"
	"pcbuild/internal/database"
	"regexp"
	"strconv"
	"strings"

	"github.com/chromedp/chromedp"
	"gorm.io/gorm"
)

var db *gorm.DB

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

	db, err = database.Connect()
	if err != nil {
		return fmt.Errorf("error connecting to database: %v", err)
	}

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

	var shop database.Shop
	db.Model(&database.Shop{}).Where("name like ?", "ДНС").Find(&shop)
	if err != nil {
		return fmt.Errorf("error getting shop for ДНС: %s", err)
	}

	typeName := titleGroups[1]
	switch strings.ToLower(typeName) {
	case "процессор":
		err = addCpu(shop.ID, brandName, restName, url.String(), price)
		if err != nil {
			return fmt.Errorf("error adding cpu: %s", err)
		}
	default:
		log.Fatalf("unknown part type: %s", typeName)
	}

	return nil
}

func addCpu(shopID uint, brandName, name, url string, price int) error {
	var brand *database.Brand
	db.Model(&database.Brand{}).Where("name like ?", brandName).Find(&brand)
	if db.Error != nil {
		return fmt.Errorf("error getting brand: %s", db.Error)
	}
	if brand == nil {
		log.Fatalf("unknown brand: %s", brandName)
	}

	cpu := database.CPU{
		Part: database.Part{
			BrandID: brand.ID,
			ShopID: shopID,
			Name: name,
			Url: url,
			Price: price,
		},
	}
	db.Create(&cpu)
	if db.Error != nil {
		return fmt.Errorf("error adding cpu: %s", db.Error)
	}

	log.Printf("added a new cpu: %v", cpu)
	return nil
}
