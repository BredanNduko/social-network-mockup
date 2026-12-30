-- The hash in 000015 was not a hash of "password", so nobody could sign in to the demo
-- accounts. Accounts whose password has been changed since are left alone.
UPDATE users
SET password_hash = '$2a$10$/NMle77M/pDzPu1oOgPEE.rcNusNw2sfBEMoVVLuKDqDV76VbrLem'
WHERE password_hash = '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy';
