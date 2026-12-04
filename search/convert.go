package search

import (
	"encoding/base64"
	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/johnbalvin/gobnb/trace"
	"github.com/johnbalvin/gobnb/utils"
)

func (rs rootdatapresentationstayssearchResults) standardize() []Data {
	var datas []Data
	for _, result := range rs.Results {
		if result.Typename != "" && result.Typename != "StaySearchResult" {
			continue
		}
		lt := result.DemandStayListing
		pr := result.StructuredDisplayPrice
		data := Data{
			RoomID: decodeRoomID(lt.ID),
			Name:   lt.Description.Name.Value,
			Title:  result.Title,
			Price: PriceData{
				Unit: UnitPrice{
					Qualifier: pr.PrimaryLine.Qualifier,
				},
			},
			Coordinates: Coordinates{
				Latitude: lt.Location.Coordinate.Latitude,
				Longitud: lt.Location.Coordinate.Longitude,
			},
		}
		for _, badge := range result.Badges {
			data.Badges = append(data.Badges, badge.LoggingContext.BadgeType)
		}
		splited := strings.Split(result.AvgRatingLocalized, " ")
		if len(splited) == 2 {
			rating, err := strconv.ParseFloat(strings.ReplaceAll(splited[0], ",", "."), 32)
			if err != nil {
				errData := trace.NewOrAdd(1, "search", "standardize", err, result.AvgRatingLocalized)
				log.Println(errData)
			} else {
				data.Rating.Value = float32(rating)
				reviewCountS := regexNumber.FindString(splited[1])
				reviewCount, err := strconv.Atoi(reviewCountS)
				if err != nil {
					errData := trace.NewOrAdd(2, "search", "standardize", err, result.AvgRatingLocalized)
					log.Println(errData)
				} else {
					data.Rating.ReviewCount = reviewCount
				}
			}
		}
		priceToUse := pr.PrimaryLine.OriginalPrice
		if priceToUse == "" {
			priceToUse = pr.PrimaryLine.Price
		}
		if priceToUse != "" {
			ammount, currency, err := utils.ParsePriceSymbol(priceToUse)
			if err != nil {
				errData := trace.NewOrAdd(3, "search", "standardize", err, pr.SecondaryLine.Price)
				log.Println(errData)
			} else {
				data.Price.Unit.CurrencySymbol = currency
				data.Price.Unit.Amount = ammount
			}
		}
		if pr.PrimaryLine.DiscountedPrice != "" {
			ammount, _, err := utils.ParsePriceSymbol(pr.PrimaryLine.DiscountedPrice)
			if err != nil {
				errData := trace.NewOrAdd(4, "search", "standardize", err, pr.SecondaryLine.Price)
				log.Println(errData)
			} else {
				data.Price.Unit.Discount = ammount
			}
		}
		if pr.SecondaryLine.Price != "" {
			splited := strings.Split(pr.SecondaryLine.Price, " ")
			var priceToUse string
			switch len(splited) {
			case 2:
				priceToUse = splited[0]
			case 3:
				splited = splited[:len(splited)-1]
				priceToUse = strings.Join(splited, "")
			default:
				errData := trace.NewOrAdd(5, "search", "standardize", trace.ErrParameter, pr.SecondaryLine.Price)
				log.Println(errData)
				priceToUse = ""
			}
			if priceToUse != "" {
				ammount, currency, err := utils.ParsePriceSymbol(priceToUse)
				if err != nil {
					errData := trace.NewOrAdd(6, "search", "standardize", err, pr.SecondaryLine.Price)
					log.Println(errData)
				} else {
					data.Price.Total.CurrencySymbol = currency
					data.Price.Total.Amount = ammount
				}
			}
		}
		for _, priceDetail := range pr.ExplanationData.PriceDetails {
			for _, item := range priceDetail.Items {
				ammount, currency, err := utils.ParsePriceSymbol(item.PriceString)
				if err != nil {
					errData := trace.NewOrAdd(7, "search", "standardize", err, item.PriceString)
					log.Println(errData)
					continue
				}
				data.Price.BreakDown = append(data.Price.BreakDown, PriceBreakDown{
					Description:    item.Description,
					Amount:         ammount,
					CurrencySymbol: currency,
				})
				switch item.Typename {
				case "DiscountedExplanationLineItem", "DISCOUNTED_EXPLANATION_LINE_ITEM":
					switch item.Description {
					case "Long stay discount":
						data.LongStayDiscount.Amount = ammount
						data.LongStayDiscount.CurrencySymbol = currency
					}
				case "DefaultExplanationLineItem", "DEFAULT_EXPLANATION_LINE_ITEM":
					switch item.Description {
					case "Cleaning fee":
						data.Fee.Cleaning.Amount = ammount
						data.Fee.Cleaning.CurrencySymbol = currency
					case "Airbnb service fee":
						data.Fee.Airbn.Amount = ammount
						data.Fee.Airbn.CurrencySymbol = currency
					}
				}
			}
		}
		for _, imgData := range result.ContextualPictures {
			img := Img{
				URL: imgData.Picture,
			}
			data.Images = append(data.Images, img)
		}
		datas = append(datas, data)
	}
	return datas
}

var roomIDRegex = regexp.MustCompile(`[0-9]+$`)

func decodeRoomID(value string) int64 {
	if value == "" {
		return 0
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return 0
	}
	match := roomIDRegex.FindString(string(decoded))
	if match == "" {
		return 0
	}
	id, err := strconv.ParseInt(match, 10, 64)
	if err != nil {
		return 0
	}
	return id
}
