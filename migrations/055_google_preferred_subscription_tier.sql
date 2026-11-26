ALTER TABLE google_settings ADD COLUMN preferred_subscription_tier TEXT NOT NULL DEFAULT 'none'
    CHECK (preferred_subscription_tier IN ('none', 'g1-ultra-tier', 'g1-ultra-lite-tier', 'g1-pro-tier', 'g1-free-tier'));
