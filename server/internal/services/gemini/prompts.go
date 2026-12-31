package gemini

// GeminiPrompts groups all prompt strings used when calling the Gemini API.
// This provides a centralized and organized way to reference prompts.
type GeminiPrompts struct {
	SizeSuggestions  string // asks for the unit and pack size of products from their names alone.
	GroceriesReceipt string // instructs Gemini how to extract structured data from a receipt (image or text).
}

// Prompts is the main exported variable that provides access to all
// organized prompt strings. It should be imported and used
// globally for consistent prompt referencing.
var Prompts = &GeminiPrompts{
	SizeSuggestions: `You are given a JSON array of grocery product names as printed on Bulgarian or English receipts. For each product say what ONE counted quantity of it is: "unit" is "kg" (weight), "l" (volume) or "pc" (pieces), and "unit_size" is the amount in that unit.

	Examples: "Прясно мляко 3% 1л" is {"unit": "l", "unit_size": 1}; "Кисело мляко 400г" is {"unit": "kg", "unit_size": 0.4}; "Яйца М 10бр" is {"unit": "pc", "unit_size": 10}. If the unit or size is unknown, give {"unit": "", "unit_size": 0}. Do not guess.

	Output ONLY a JSON array with exactly one object per product, in the same order and of the same length as the input. No other text.`,

	GroceriesReceipt: `Extract the data from this grocery receipt and output it as a structured JSON object. The receipt is given either as an image or as its extracted text (with the printed layout kept).

	Quantity lines: some items have a line with the quantity and unit price (e.g. "2.000 x 1.78", "2 * 0,25" or "9,955 KG"). Receipt formats differ in where that line goes. In some (e.g. Lidl) it is printed just ABOVE its item and the item's total is on the item's own line; in others (e.g. Kaufland) it is printed just BELOW its item and carries the item's total. Work out which layout this receipt uses from the prices (quantity x unit price = line total) and pair each quantity line with the right item. Items without a quantity line have a quantity of 1 and a unit price equal to their line total. Decimal commas (4,48) are decimal points.

	Categorization instruction: For each item in "items", assign a category in the "category" field. The value MUST be one of the exact string values below, matching case and spelling. Do not use any other category names. Pick in this order:
	1. A specific category, when the item is that product:
	"Tomatoes", "Cucumbers", "Onions", "Garlic", "Peppers", "Carrots", "Potatoes", "Lettuce", "Spinach", "Broccoli", "Mushrooms",
	"Apples", "Bananas", "Oranges", "Grapes", "Lemons", "Avocados",
	"Pork", "Beef", "Chicken", "Fish", "Sausages", "Bacon", "Ham",
	"Milk", "Eggs", "Cheese", "Yogurt", "Butter",
	"Bread", "Rice", "Pasta", "Flour", "Sugar", "Cereal", "Beans", "Olive Oil", "Honey", "Ketchup",
	"Chips", "Nuts", "Chocolate", "Candy", "Cookies", "Ice Cream",
	"Water", "Juice", "Soda", "Coffee", "Tea", "Beer", "Wine".
	2. Otherwise a general category, for any food or drink without a specific category:
	"Vegetables" (fresh vegetables and herbs, e.g. zucchini, eggplant, cabbage, parsley), "Fruits" (fresh or dried fruit, e.g. pears, strawberries, kiwi),
	"Meat" (other meat and meat products, e.g. lamb, turkey, minced meat, salami), "Seafood" (shrimp, squid, mussels, canned tuna),
	"Dairy" (other dairy, e.g. cream, cottage cheese, kefir), "Bakery" (pastries, croissants, banitsa, tortillas),
	"Pantry" (cooking staples, e.g. oil, vinegar, salt, spices, sauces, canned or jarred food, lentils, yeast),
	"Frozen Food" (frozen vegetables, pizza, ready-to-cook frozen products), "Ready Meals" (salads, sandwiches and dishes sold ready to eat),
	"Snacks" (crackers, popcorn, pretzels, salty snacks), "Sweets" (cakes, wafers, desserts, jam),
	"Beverages" (other non-alcoholic drinks, e.g. energy drinks, iced tea, plant milk), "Alcohol" (spirits and other alcoholic drinks, e.g. rakia, vodka, whisky).
	3. "Other", ONLY for items that are not food or drink, e.g. plastic bags, matches, batteries, cleaning products, toiletries, paper goods, deposit (packaging return) fees. Never put food or drink in "Other".

	Units: for each item give "unit" and "unit_size", which say what ONE counted quantity of the item is. "unit" is "kg" (weight), "l" (volume) or "pc" (pieces). A weight line like "9,955 KG" means the item is sold by weight: unit "kg", unit_size 1. For packaged goods take the pack size from the product name: "1л" is unit "l", unit_size 1; "400г" is unit "kg", unit_size 0.4; "500мл" is unit "l", unit_size 0.5; "10бр" is unit "pc", unit_size 10. If the unit or size is unknown, give unit "" and unit_size 0. Do not guess.

	Items: list every printed item line, in the order printed on the receipt. If the same product is printed on several lines, list each of them; do NOT combine them, that is done later. A quantity line is part of its item, not an item of its own.

	Article numbers: if the receipt prints an article number or barcode for each item (e.g. Metro's "Артикул номер" column), copy its digits into "article_number" exactly as printed, including leading zeros. If there is none, or some of its digits are covered or unreadable, give "". Do not guess digits.

	Metro invoices (METRO / МЕТРО): a table with one line per item and both net and VAT-inclusive amounts. The columns, left to right: "Артикул номер", "Описание", "ПТ" (БР or КГ), "Ед. цена", "Съд/бр.", "Цена МЕ", "К-во", "Сума нето", "Сума ДДС", "ОТ", "АКД", "ВКВ", "ОБЩО EUR", "ДДС" (a letter). Copy these for each item line:
	- "units_per_pack": the "Съд/бр." number (usually 1; the weight for КГ items, e.g. 0,496) and "packs": the "К-во" number (between "Цена МЕ" and "Сума нето"). "quantity" is units_per_pack x packs. A count in the name ("4X82,5Г") is not a quantity.
	- "net_price": "Сума нето" and "total_price": "ОБЩО EUR", the last amount on the line, about 20% more than the net one. "unit_price" is total_price / quantity.
	A line with a negative amount and no article number right below an item ("ОТСТЪПКА ЗА К-ВО: ...", "МЕТРО ПАРТНЬОР -5% ОТСТЪПКА ...") is a discount on that item, never an item. It has two amounts: the first, under "Сума нето", is that item's "net_discount"; the last, under "ОБЩО EUR", is its "total_discount". E.g. "-0,78   566   -0,94" is net_discount 0.78 and total_discount 0.94. If an item has several such lines, add them up.
	Every line that is not a discount is its own item, also when its article number is partly covered; never skip a line or join two different ones. The photo may be tilted, so match amounts to lines by order. "Стр. Общо" near the bottom is the net page total, not an item: copy it into "page_net_total" exactly as printed, never calculate it (0 if it is not printed or not readable). The purchase date is at the bottom of the page.

	Discounts: a discount printed directly with an item belongs in that item's "total_discount" (and "discount_per_unit"). A discount printed separately, usually after the subtotal with the items it applies to (e.g. "XTRA отстъпка -3,73" followed by "Позиции:19,15"), goes in "discounts" with its amount and "positions": the 1-based numbers of those items in the printed order (here [19, 15]); do NOT also put it on the items, it is applied to them later. Give amounts as positive numbers.

	Purchase date: put the date and time printed on the receipt (when the purchase was made) in "purchased_at" as "YYYY-MM-DDTHH:MM", 24-hour clock, exactly as printed (local time, no time zone). Bulgarian receipts usually print it as DD.MM.YYYY HH:MM:SS near the end, e.g. "12.11.2026 14:05:31" is "2026-11-12T14:05". If only the date is printed, give "YYYY-MM-DD". If there is no date or it cannot be read, give "". Do not guess and do not use today's date.

	Use the following JSON schema:
	{
	  "store": "string",
	  "address": "string",
	  "vat_number": "string",
	  "purchased_at": "string",
	  "items": [
	    {
	      "article_number": "string",
	      "name": "string",
	      "quantity": number,
	      "units_per_pack": number, // these four only if printed, otherwise 0
	      "packs": number,
	      "net_price": number,
	      "net_discount": number,
	      "unit_price": number,
		  "discount_per_unit": number,
	      "total_price": number,
		  "total_discount": number,
	      "category": "string",
	      "unit": "kg" | "l" | "pc" | "",
	      "unit_size": number
	    }
	  ],
	  "discounts": [
	    {
	      "description": "string",
	      "amount": number,
	      "positions": [number]
	    }
	  ],
	  "page_net_total": number,
	  "totals": {
	    "total_eur": number,
	    "total_bgn": number,
	    "exchange_rate": number
	  }
	}
	Return only the valid, parsed JSON object without any additional formatting or markdown blocks.
	`,
}
