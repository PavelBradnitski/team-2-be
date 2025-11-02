CREATE TABLE profiles (
    id BIGSERIAL PRIMARY KEY,
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    avatar_url VARCHAR(1024),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE FUNCTION set_profiles_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_profiles_updated_at
BEFORE UPDATE ON profiles
FOR EACH ROW
EXECUTE FUNCTION set_profiles_updated_at();

INSERT INTO profiles (id, first_name, last_name, avatar_url)
VALUES (1, 'Admin', 'User', NULL)
ON CONFLICT (id) DO NOTHING;

SELECT setval('profiles_id_seq', COALESCE((SELECT MAX(id) FROM profiles), 1), true);
