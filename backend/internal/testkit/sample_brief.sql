-- Reachable audience of the sample brief, written by hand (R4b):
-- "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki
-- kullanıcılar" = city İstanbul AND at least one cart_add in the last 30 days
-- AND no purchase in the last 30 days (Y2), per channel: consent IS TRUE, a
-- valid normalized address, one message per address.
-- The segment compiler is compared with this query and never with itself.
-- Used by the Go tests (testkit.SampleBriefReach) and by scripts/api-smoke.sh.
WITH matched AS (
    SELECT u.*
    FROM users u
    WHERE u.city_code = 'istanbul'
      AND EXISTS (SELECT 1 FROM user_events e
                  WHERE e.user_id = u.id AND e.type = 'cart_add'
                    AND e.occurred_at >= clock.app_now() - interval '30 days')
      AND NOT EXISTS (SELECT 1 FROM user_events e
                      WHERE e.user_id = u.id AND e.type = 'purchase'
                        AND e.occurred_at >= clock.app_now() - interval '30 days')
)
SELECT (SELECT count(DISTINCT phone_e164) FROM matched WHERE sms_consent IS TRUE AND phone_e164 IS NOT NULL) AS sms,
       (SELECT count(DISTINCT email_norm) FROM matched WHERE email_consent IS TRUE AND email_norm IS NOT NULL) AS email;
