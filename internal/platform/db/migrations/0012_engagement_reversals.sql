-- 0012_engagement_reversals.sql
-- An admin can take back what a verified engagement paid, for fraud, a
-- brand's refund or a mistake. The engagement stays verified, since it did
-- happen, and records when and why its payment was reversed. The ledger
-- holds the reversal itself, under the key reverse:engagement:<id>.

ALTER TABLE engagements
    ADD COLUMN reversed_at     TIMESTAMPTZ,
    ADD COLUMN reversal_reason TEXT CHECK (reversal_reason IN ('fraud', 'brand_refund', 'mistake')),
    ADD CHECK ((reversed_at IS NULL) = (reversal_reason IS NULL)),
    ADD CHECK (reversed_at IS NULL OR status = 'verified');

-- Reversed engagements, for reconciliation and reporting.
CREATE INDEX engagements_reversed_idx ON engagements (reversed_at) WHERE reversed_at IS NOT NULL;
