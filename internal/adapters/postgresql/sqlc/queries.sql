-- name: ListProducts :many
SELECT * FROM products;


-- name: FindProductByID :one
SELECT * FROM products
WHERE id=$1;

-- name: CreateProduct :one
INSERT INTO products (name, price, quantity)
VALUES ($1, $2, $3)
RETURNING *;

-- name: CreateUser :one
INSERT INTO users (name, email, password_hash)
VALUES ($1, $2, $3)
RETURNING id, name, email, role, created_at, updated_at;

-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE email = $1
LIMIT 1;

-- name: GetUserByID :one
SELECT id, name, email, role, created_at, updated_at
FROM users
WHERE id = $1
LIMIT 1;

-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (
    user_id,
    token_hash,
    family_id,
    expires_at
)
VALUES ($1, $2, $3, $4)
RETURNING *;


-- name: GetValidRefreshToken :one
SELECT *
FROM refresh_tokens
WHERE token_hash = $1
  AND expires_at > NOW()
  AND revoked_at IS NULL
LIMIT 1;


-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = NOW()
WHERE token_hash = $1
  AND revoked_at IS NULL;


-- name: RevokeRefreshTokenFamily :exec
UPDATE refresh_tokens
SET revoked_at = NOW()
WHERE family_id = $1
  AND revoked_at IS NULL;


-- name: CreateOrder :one
INSERT INTO orders (user_id, total_amount)
VALUES ($1, $2)
RETURNING *;


-- name: GetOrderByID :one
SELECT * FROM orders
WHERE id=$1 AND user_id=$2
LIMIT 1;


-- name: ListOrdersByUserID :many
SELECT * FROM orders
WHERE user_id=$1
ORDER BY created_at DESC;


-- name: CreateOrderItem :one
INSERT INTO order_items (
  order_id,
  product_id,
  quantity,
  unit_price,
  subtotal
)
VALUES ($1,$2,$3,$4, $5)
RETURNING *;


-- name: ListOrderItemsByOrderID :many
SELECT * FROM order_items
WHERE order_id=$1;


-- name: CreatePayment :one
INSERT INTO payments (order_id, amount)
VALUES ($1,$2)
RETURNING *;


-- name: GetPaymentByID :one
SELECT * FROM payments
WHERE id=$1
LIMIT 1;


-- name: ListPaymentsByOrderID :many
SELECT * FROM payments
WHERE order_id=$1
ORDER BY created_at DESC;


-- name: UpdatePaymentProviderOrderID :one
UPDATE payments
SET provider_order_id=$2,
    status='pending',
    updated_at=NOW()
WHERE id=$1
RETURNING *;


-- name: UpdatePaymentStatus :one
UPDATE payments
SET status=$2,
    provider_payment_id=$3,
    updated_at=NOW()
WHERE id=$1
RETURNING *;


-- name: GetProductForUpdate :one
SELECT *
FROM products
WHERE id = $1
FOR UPDATE;


-- name: DecreaseProductStock :one
UPDATE products
SET quantity=quantity-$2
WHERE id=$1 AND quantity >= $2
RETURNING *;


-- name: GetPaymentByProviderOrderID :one
SELECT * FROM payments
WHERE provider_order_id=$1
LIMIT 1;


-- name: UpdateOrderStatus :one
UPDATE orders
SET status=$2,
    updated_at=NOW()
WHERE id=$1
RETURNING *;


-- name: GetPaymentByIDForUpdate :one
SELECT *
FROM payments
WHERE id = $1
FOR UPDATE;


-- name: CreateWebhookEvent :exec
INSERT INTO webhook_events (provider, event_id, event_type, payload)
VALUES ('razorpay', $1, $2, $3) 
ON CONFLICT (provider, event_id) DO NOTHING;


-- name: ClaimPendingWebhookEvent :one
WITH next_event AS (
    SELECT id
    FROM webhook_events
    WHERE (
        status = 'pending'
        OR (status = 'failed' AND attempts < 5)
    )
    AND next_attempt_at <= NOW()
    ORDER BY received_at ASC
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
UPDATE webhook_events AS we
SET status = 'processing',
    attempts = attempts + 1,
    processing_started_at = NOW()
FROM next_event
WHERE we.id = next_event.id
RETURNING we.*;


-- name: MarkWebhookEventAsProcessed :exec
UPDATE webhook_events
SET status = 'processed',
    processed_at = NOW(),
    last_error = NULL
WHERE id = $1;


-- name: MarkWebhookEventAsFailed :exec
UPDATE webhook_events
SET status = 'failed',
    last_error = $2,
    next_attempt_at = CASE
        WHEN attempts = 1 THEN NOW() + INTERVAL '30 seconds'
        WHEN attempts = 2 THEN NOW() + INTERVAL '2 minutes'
        WHEN attempts = 3 THEN NOW() + INTERVAL '5 minutes'
        WHEN attempts = 4 THEN NOW() + INTERVAL '15 minutes'
        ELSE NOW()
    END
WHERE id = $1;


-- name: RecoverStaleWebhookEvents :exec
UPDATE webhook_events
SET status = 'failed',
    last_error = 'worker timed out while processing event',
    next_attempt_at = NOW(),
    processing_started_at = NULL
WHERE status = 'processing'
  AND processing_started_at < NOW() - INTERVAL '5 minutes';


-- name: CreateDiscountCampaign :one
INSERT INTO discount_campaigns (
    name,
    description,
    discount_type,
    discount_value,
    start_at,
    end_at
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;


-- name: GetDiscountCampaignByID :one
SELECT * FROM discount_campaigns
WHERE id=$1
LIMIT 1;


-- name: ListDiscountCampaigns :many
SELECT * FROM discount_campaigns
ORDER BY created_at DESC;


-- name: ListDiscountCampaignsByStatus :many
SELECT * FROM discount_campaigns
WHERE status=$1
ORDER BY created_at DESC;


-- name: UpdateDiscountCampaign :one
UPDATE discount_campaigns
SET name=$2,
    description=$3,
    discount_type=$4,
    discount_value=$5,
    start_at=$6,
    end_at=$7,
    updated_at=NOw()
WHERE id=$1 AND status='draft'
RETURNING *;


-- name: ActivateDiscountCampaign :one
UPDATE discount_campaigns
SET status = 'active',
    updated_at = NOW()
WHERE id = $1
  AND status = 'draft'
  AND EXISTS (
      SELECT 1
      FROM discount_campaigns_products
      WHERE campaign_id = $1
  )
RETURNING *;


-- name: CancelDiscountCampaign :one
UPDATE discount_campaigns
SET status='cancelled',
    updated_at=NOW()
WHERE id=$1 AND status IN ('draft', 'active')
RETURNING *;


-- name: AddProductToDiscountCampaign :exec
INSERT INTO discount_campaigns_products (
    campaign_id,
    product_id
)
VALUES ($1, $2)
ON CONFLICT (campaign_id, product_id) DO NOTHING;


-- name: RemoveProductFromDiscountCampaign :execrows
DELETE FROM discount_campaigns_products
WHERE campaign_id=$1 AND product_id=$2;


-- name: GetDiscountCampaignForUpdate :one
SELECT *
FROM discount_campaigns
WHERE id = $1
FOR UPDATE;


-- name: ListProductsByDiscountCampaign :many
SELECT p.* FROM products p 
INNER JOIN discount_campaigns_products dcp 
    ON dcp.product_id=p.id
WHERE dcp.campaign_id=$1
ORDER BY p.id;


-- name: ListDiscountCampaignsByProduct :many
SELECT dc.*
FROM discount_campaigns dc
INNER JOIN discount_campaigns_products dcp
    ON dcp.campaign_id = dc.id
WHERE dcp.product_id = $1
ORDER BY dc.created_at DESC;


-- name: ListEligibleDiscountCampaignsByProduct :many
SELECT dc.*
FROM discount_campaigns dc
INNER JOIN discount_campaigns_products dcp
    ON dcp.campaign_id = dc.id
WHERE dcp.product_id = $1
  AND dc.status = 'active'
  AND dc.start_at <= NOW()
  AND dc.end_at > NOW()
ORDER BY dc.created_at DESC;


-- name: ListEligibleDiscountCampaigns :many
SELECT *
FROM discount_campaigns
WHERE status = 'active'
  AND start_at <= NOW()
  AND end_at > NOW()
ORDER BY created_at DESC;


-- name: GetEligibleDiscountCampaignByID :one
SELECT *
FROM discount_campaigns
WHERE id = $1
  AND status = 'active'
  AND start_at <= NOW()
  AND end_at > NOW()
LIMIT 1;


-- name: CountProductsInDiscountCampaign :one
SELECT COUNT(*)
FROM discount_campaigns_products
WHERE campaign_id = $1;


-- name: ListEligibleDiscountCampaignsByProducts :many
SELECT 
    dcp.product_id,
    dc.id AS campaign_id,
    dc.discount_type,
    dc.discount_value
FROM discount_campaigns dc
INNER JOIN discount_campaigns_products dcp
    ON dcp.campaign_id=dc.id
WHERE dcp.product_id = ANY($1::bigint[])
  AND dc.status = 'active'
  AND dc.start_at <= NOW()
  AND dc.end_at > NOW()
ORDER BY dc.created_at DESC;


-- name: SearchProducts :many
SELECT *
FROM products
WHERE
    name ILIKE '%' || sqlc.arg(search_query)::text || '%'
    OR (
        SELECT COUNT(*)
        FROM unnest(string_to_array(trim(sqlc.arg(search_query)::text), ' ')) AS word
        WHERE name ILIKE '%' || word || '%'
    ) = array_length(string_to_array(trim(sqlc.arg(search_query)::text), ' '), 1)
    OR (
        SELECT COUNT(*)
        FROM unnest(string_to_array(trim(sqlc.arg(search_query)::text), ' ')) AS query_word
        WHERE EXISTS (
            SELECT 1
            FROM regexp_split_to_table(products.name, ' ') AS product_word
            WHERE product_word ILIKE '%' || query_word || '%'
               OR similarity(product_word, query_word) >= 0.3
        )
    ) = array_length(string_to_array(trim(sqlc.arg(search_query)::text), ' '), 1)
ORDER BY
    CASE
        WHEN LOWER(name) = LOWER(trim(sqlc.arg(search_query)::text)) THEN 0
        ELSE 1
    END,
    (
        SELECT COUNT(*)
        FROM unnest(string_to_array(trim(sqlc.arg(search_query)::text), ' ')) AS query_word
        WHERE EXISTS (
            SELECT 1
            FROM regexp_split_to_table(products.name, ' ') AS product_word
            WHERE product_word ILIKE '%' || query_word || '%'
        )
    ) DESC,
    similarity(name, sqlc.arg(search_query)::text) DESC,
    (
        LENGTH(name) - LENGTH(REPLACE(name, ' ', ''))
    ),
    LENGTH(name),
    id
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);


-- name: CountSearchProducts :one
SELECT COUNT(*)
FROM products
WHERE
    name ILIKE '%' || sqlc.arg(search_query)::text || '%'
    OR (
        SELECT COUNT(*)
        FROM unnest(string_to_array(trim(sqlc.arg(search_query)::text), ' ')) AS word
        WHERE name ILIKE '%' || word || '%'
    ) = array_length(string_to_array(trim(sqlc.arg(search_query)::text), ' '), 1)
    OR (
        SELECT COUNT(*)
        FROM unnest(string_to_array(trim(sqlc.arg(search_query)::text), ' ')) AS query_word
        WHERE EXISTS (
            SELECT 1
            FROM regexp_split_to_table(products.name, ' ') AS product_word
            WHERE product_word ILIKE '%' || query_word || '%'
               OR similarity(product_word, query_word) >= 0.3
        )
    ) = array_length(string_to_array(trim(sqlc.arg(search_query)::text), ' '), 1);


-- name: CreateNotification :one
INSERT INTO notification_outbox (
    channel,
    recipient,
    subject,
    html_body,
    text_body,
    idempotency_key
)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (idempotency_key) DO NOTHING
RETURNING *;


-- name: GetNotificationByIdempotencyKey :one
SELECT *
FROM notification_outbox
WHERE idempotency_key = $1
LIMIT 1;


-- name: ClaimPendingNotification :one
WITH next_notification AS (
    SELECT id
    FROM notification_outbox
    WHERE status IN ('pending', 'failed')
      AND attempts < 5
      AND next_attempt_at <= NOW()
    ORDER BY next_attempt_at ASC, created_at ASC
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
UPDATE notification_outbox AS n
SET status = 'processing',
    attempts = attempts + 1,
    processing_started_at = NOW()
FROM next_notification
WHERE n.id = next_notification.id
RETURNING n.*;


-- name: MarkNotificationAsSent :exec
UPDATE notification_outbox
SET status = 'sent',
    sent_at = NOW(),
    processing_started_at = NULL,
    last_error = NULL
WHERE id = $1;


-- name: MarkNotificationAsFailed :exec
UPDATE notification_outbox
SET status = CASE
        WHEN attempts >= 5 THEN 'dead'
        ELSE 'failed'
    END,
    last_error = $2,
    processing_started_at = NULL,
    next_attempt_at = CASE
        WHEN attempts = 1 THEN NOW() + INTERVAL '30 seconds'
        WHEN attempts = 2 THEN NOW() + INTERVAL '2 minutes'
        WHEN attempts = 3 THEN NOW() + INTERVAL '5 minutes'
        WHEN attempts = 4 THEN NOW() + INTERVAL '15 minutes'
        ELSE NOW()
    END
WHERE id = $1
  AND status = 'processing';


-- name: RecoverStaleNotifications :exec
UPDATE notification_outbox
SET status = CASE
        WHEN attempts >= 5 THEN 'dead'
        ELSE 'failed'
    END,
    last_error = 'worker timed out while processing notification',
    next_attempt_at = NOW(),
    processing_started_at = NULL
WHERE status = 'processing'
  AND processing_started_at < NOW() - INTERVAL '5 minutes';