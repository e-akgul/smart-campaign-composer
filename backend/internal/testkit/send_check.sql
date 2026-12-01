-- Send-check (D24): a finished send's numbers next to the mock provider's own
-- records, per channel. scripts/send-check.sh and the Go tests run this same
-- file. The campaign comes from the setting scc.check_campaign, set by the
-- caller with set_config(), so no value is ever pasted into the SQL text.
--
-- sent                 messages in status sent (the dashboard's number)
-- accepted             the provider's accepted reservations of the campaign's keys
-- duplicate_addresses  accepted messages beyond one per address (must be 0)
-- double_accepts       keys the provider accepted more than once (must be 0)
-- requests, attempts   requests the provider logged; attempts the worker recorded
--                      that reached it: an HTTP answer, or written and unanswered
--                      (a refused connection is an attempt the provider never saw)
-- rate_limited         the provider's own "too fast" 429s (must be 0)
-- fault_429            the provider's injected 429s (expected, shown apart)
-- peak                 most requests of the channel in any 1 s window while the
--                      campaign was sending, all campaigns together, as the
--                      provider logged their arrival (≤ 100)
-- sent_peak            the same window over our side: attempts by the moment
--                      the request left the worker (send_attempts.started_at),
--                      all campaigns together (≤ 100). Next to peak it tells
--                      whether an excess began when we sent or only on arrival.
--                      A refused connection counts too, so it errs high.
WITH c AS (
    SELECT id, status, send_started_at, coalesce(completed_at, clock.app_now()) AS ended_at
    FROM campaigns WHERE id = current_setting('scc.check_campaign')::uuid
), m AS (
    SELECT m.id::text AS key, m.channel, m.status FROM messages m JOIN c ON c.id = m.campaign_id
), msg AS (
    SELECT channel, count(*) AS total, count(*) FILTER (WHERE status = 'sent') AS sent FROM m GROUP BY channel
), acc AS (
    SELECT r.channel, count(*) AS accepted, count(*) - count(DISTINCT r.to_address) AS duplicate_addresses
    FROM mock_provider.reservations r JOIN m ON m.key = r.key
    WHERE r.status = 'accepted' GROUP BY r.channel
), lg AS (
    SELECT l.channel, l.key, l.outcome FROM mock_provider.request_log l JOIN m ON m.key = l.key
), log AS (
    SELECT channel, count(*) AS requests,
           count(*) FILTER (WHERE outcome = 'rate_limited') AS rate_limited,
           count(*) FILTER (WHERE outcome = 'fault_429') AS fault_429
    FROM lg GROUP BY channel
), dbl AS (
    SELECT channel, count(*) AS double_accepts FROM (
        SELECT channel, key FROM lg WHERE outcome IN ('accepted', 'timeout_after_accept')
        GROUP BY channel, key HAVING count(*) > 1) k
    GROUP BY channel
), att AS (
    SELECT a.channel, count(*) FILTER (WHERE a.http_status IS NOT NULL OR a.outcome = 'ambiguous') AS attempts
    FROM send_attempts a JOIN c ON c.id = a.campaign_id GROUP BY a.channel
), peak AS (
    SELECT channel, max(n) AS peak FROM (
        SELECT l.channel, count(*) OVER (PARTITION BY l.channel ORDER BY l.received_at
               RANGE BETWEEN CURRENT ROW AND interval '999999 microseconds' FOLLOWING) AS n
        FROM mock_provider.request_log l, c
        WHERE l.received_at >= c.send_started_at AND l.received_at <= c.ended_at) w
    GROUP BY channel
), sent_peak AS (
    SELECT channel, max(n) AS sent_peak FROM (
        SELECT a.channel, count(*) OVER (PARTITION BY a.channel ORDER BY a.started_at
               RANGE BETWEEN CURRENT ROW AND interval '999999 microseconds' FOLLOWING) AS n
        FROM send_attempts a, c
        WHERE a.started_at >= c.send_started_at AND a.started_at <= c.ended_at) w
    GROUP BY channel
)
SELECT msg.channel, (SELECT status FROM c), msg.total, msg.sent,
       coalesce(acc.accepted, 0), coalesce(acc.duplicate_addresses, 0), coalesce(dbl.double_accepts, 0),
       coalesce(log.requests, 0), coalesce(att.attempts, 0),
       coalesce(log.rate_limited, 0), coalesce(log.fault_429, 0), coalesce(peak.peak, 0),
       coalesce(sent_peak.sent_peak, 0)
FROM msg
LEFT JOIN acc USING (channel) LEFT JOIN dbl USING (channel) LEFT JOIN log USING (channel)
LEFT JOIN att USING (channel) LEFT JOIN peak USING (channel) LEFT JOIN sent_peak USING (channel)
ORDER BY msg.channel DESC
