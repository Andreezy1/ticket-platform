ALTER TABLE events
    DROP CONSTRAINT chk_events_status,
    ADD CONSTRAINT chk_events_status
    CHECK (status IN ('draft', 'published', 'postponed', 'cancelled', 'archived'));