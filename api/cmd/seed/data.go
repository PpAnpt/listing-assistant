package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"

	"listing-assistant/api/internal/ai"
)

const demoPassword = "demo-test-123"

type account struct {
	email       string
	displayName string
	items       []item
}

// item is one demo listing. Its title is built from itemType, brand, model and color, the same
// way a real one is, and must be unique within an account: that is how a second run finds it.
type item struct {
	category string
	itemType string
	brand    string
	model    string
	color    string
	// field and detail add one more line to the description
	field  string
	detail string
	price  int
	hidden bool
}

var accounts = []account{
	{email: "many@example.com", displayName: "Demo Many", items: []item{
		{category: "phone", itemType: "Mobile phone", brand: "Samsung", model: "Galaxy A54", color: "Black", field: "defect", detail: "Small scratch on the back cover", price: 6500},
		{category: "camera", itemType: "Mirrorless camera", brand: "Sony", model: "A6000", color: "Silver", field: "accessory", detail: "Kit lens and strap", price: 11900},
		{category: "computer", itemType: "Laptop", brand: "Lenovo", model: "ThinkPad T480", color: "Black", field: "accessory", detail: "Charger included", price: 8900},
		{category: "clothing", itemType: "Jacket", brand: "Uniqlo", model: "Parka", color: "Green", field: "material", detail: "Nylon", price: 450},
		{category: "book", itemType: "Book", brand: "Penguin", model: "Classics box set", color: "Orange", field: "defect", detail: "Box corners are worn", price: 780},
		{category: "other", itemType: "Desk lamp", brand: "IKEA", model: "Tertial", color: "White", field: "material", detail: "Steel", price: 250},
		{category: "phone", itemType: "Mobile phone", brand: "Apple", model: "iPhone 12", color: "Blue", field: "accessory", detail: "Box and cable", price: 9900},
		{category: "camera", itemType: "Film camera", brand: "Canon", model: "AE-1", color: "Silver", field: "defect", detail: "Dent on the top plate", price: 4200},
		{category: "computer", itemType: "Mechanical keyboard", brand: "Keychron", model: "K2", color: "Gray", field: "accessory", detail: "Spare keycaps", price: 1800},
		{category: "clothing", itemType: "Sneakers", brand: "Nike", model: "Air Force 1", color: "White", field: "defect", detail: "Creases on the toe", price: 1500},
		{category: "book", itemType: "Textbook", brand: "Pearson", model: "University Physics", color: "Blue", field: "defect", detail: "Highlighting in two chapters", price: 320},
		{category: "other", itemType: "Acoustic guitar", brand: "Yamaha", model: "F310", color: "Brown", field: "accessory", detail: "Soft case", price: 2700},
		{category: "phone", itemType: "Mobile phone", brand: "Xiaomi", model: "Redmi Note 12", color: "Green", field: "accessory", detail: "Silicone case", price: 3900},
		{category: "camera", itemType: "Action camera", brand: "GoPro", model: "Hero 9", color: "Black", field: "accessory", detail: "Two spare batteries", price: 5600},
		{category: "computer", itemType: "Monitor", brand: "Dell", model: "P2419H", color: "Black", field: "defect", detail: "Light scratch on the stand", price: 2400},
		{category: "clothing", itemType: "Backpack", brand: "Fjallraven", model: "Kanken", color: "Yellow", field: "material", detail: "Vinylon fabric", price: 1200},
		{category: "book", itemType: "Comic set", brand: "Viz Media", model: "Volumes 1 to 10", color: "Red", field: "material", detail: "Paperback", price: 990},
		{category: "other", itemType: "Bicycle", brand: "Giant", model: "Escape 3", color: "Red", field: "defect", detail: "Paint chip on the frame", price: 5200},
		{category: "phone", itemType: "Tablet phone", brand: "Samsung", model: "Galaxy Z Flip 4", color: "Purple", field: "defect", detail: "Visible crease on the inner screen", price: 12500},
		{category: "camera", itemType: "Camera lens", brand: "Sigma", model: "30mm F1.4", color: "Black", field: "accessory", detail: "Front and rear caps", price: 7300},
		{category: "computer", itemType: "Wireless mouse", brand: "Logitech", model: "MX Master 3", color: "Gray", field: "accessory", detail: "USB receiver", price: 1900},
		{category: "clothing", itemType: "Leather shoes", brand: "Dr. Martens", model: "1461", color: "Black", field: "material", detail: "Leather", price: 2300},
		{category: "book", itemType: "Cookbook", brand: "Phaidon", model: "Thailand", color: "Pink", field: "defect", detail: "Stain on the cover", price: 850},
		{category: "other", itemType: "Electric kettle", brand: "Philips", model: "HD9350", color: "Silver", field: "material", detail: "Stainless steel", price: 350},
		{category: "other", itemType: "Board game", brand: "Kosmos", model: "Catan", color: "Red", field: "defect", detail: "One corner of the box is torn", price: 600},
	}},
	{email: "few@example.com", displayName: "Demo Few", items: []item{
		{category: "phone", itemType: "Mobile phone", brand: "Google", model: "Pixel 7", color: "White", field: "accessory", detail: "Charger included", price: 8200},
		{category: "clothing", itemType: "Denim jacket", brand: "Levi's", model: "Trucker", color: "Blue", field: "material", detail: "Cotton denim", price: 900},
		{category: "other", itemType: "Office chair", brand: "Modernform", model: "Series 16", color: "Black", field: "defect", detail: "Armrest padding is torn", price: 1100, hidden: true},
	}},
	{email: "empty@example.com", displayName: "Demo Empty"},
}

// claims is the item as an AI answer, to be passed through the same rules as a real one
func (it item) claims() []ai.Claim {
	evidence := "Demo data"
	claim := func(field, value string) ai.Claim {
		return ai.Claim{Field: field, Value: value, Source: "visible", Evidence: &evidence}
	}
	return []ai.Claim{
		claim("item_type", it.itemType),
		claim("brand", it.brand),
		claim("model", it.model),
		claim("color", it.color),
		claim(it.field, it.detail),
	}
}

// placeholderPNG draws a plain picture: a colored background with a light block and a row of
// small squares that count up with n, so neighboring photos look different.
func placeholderPNG(n int) ([]byte, error) {
	palette := []color.RGBA{
		{52, 64, 201, 255}, {23, 102, 58, 255}, {133, 81, 0, 255},
		{179, 38, 30, 255}, {95, 102, 114, 255}, {112, 48, 140, 255},
	}
	img := image.NewRGBA(image.Rect(0, 0, 640, 480))
	fill := func(r image.Rectangle, c color.Color) {
		draw.Draw(img, r, &image.Uniform{C: c}, image.Point{}, draw.Src)
	}
	fill(img.Bounds(), palette[n%len(palette)])
	fill(image.Rect(160, 120, 480, 340), color.RGBA{246, 247, 249, 255})
	for i := 0; i <= n%10; i++ {
		fill(image.Rect(40+i*58, 400, 80+i*58, 440), color.White)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
