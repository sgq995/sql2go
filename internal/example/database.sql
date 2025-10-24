-- This table uses a custom name for the generated Go struct.
CREATE TABLE "order_items" -- name: "OrderItem"
(
    -- This column uses a custom name for the Go field and a custom json tag.
    id           INTEGER PRIMARY KEY AUTOINCREMENT, -- name: "ID" json:"id"
    order_id     INTEGER NOT NULL,                  -- json:"order_id"
    product_code TEXT    NOT NULL,                  -- name: "SKU" json:"sku"

    -- This field will not have a json tag.
    internal_notes TEXT
);

-- This table uses the default snake_case -> PascalCase conversion ("api_keys" -> "ApiKey").
CREATE TABLE "api_keys"
(
    -- This table only has one column.
    api_key TEXT NOT NULL PRIMARY KEY -- json:"api_key"
);

-- This table demonstrates various data types and has no json tags.
CREATE TABLE "products"
(
    product_id   TEXT      NOT NULL, -- name:"ID"
    name         VARCHAR(100) NOT NULL,
    price        DECIMAL   NOT NULL,
    is_available BOOLEAN   NOT NULL,
    created_at   TIMESTAMP NOT NULL
);