-- Demo data for local evaluation and the audit workflow.
-- All demo accounts use the password: password
INSERT INTO users (id, email, password_hash, first_name, last_name, dob, nickname, about_me, is_public)
VALUES
  ('1000000000000001', 'alice@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Alice', 'Otieno', '1998-04-12', 'alice', 'Frontend enthusiast', 1),
  ('1000000000000002', 'bob@example.com',   '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Bob', 'Omondi', '1997-09-03', 'bob', 'Backend developer', 0),
  ('1000000000000003', 'carol@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Carol', 'Achieng', '1999-01-25', 'carol', 'Community builder', 1);

INSERT INTO followers (follower_id, followee_id, status)
VALUES
  ('1000000000000001', '1000000000000002', 'accepted'),
  ('1000000000000003', '1000000000000002', 'pending'),
  ('1000000000000002', '1000000000000003', 'accepted');

INSERT INTO posts (author_id, content, privacy)
VALUES
  ('1000000000000001', 'Welcome to the social network demo.', 'public'),
  ('1000000000000002', 'This post is visible to accepted followers.', 'almost_private'),
  ('1000000000000003', 'Building communities one post at a time.', 'public');

INSERT INTO groups (id, title, description, creator_id)
VALUES ('demo-group-0001', 'Demo Community', 'A seeded group for testing invitations, posts, events and chat.', '1000000000000001');

INSERT INTO group_members (group_id, user_id, role)
VALUES
  ('demo-group-0001', '1000000000000001', 'creator'),
  ('demo-group-0001', '1000000000000002', 'member');

INSERT INTO events (id, group_id, title, description, event_time, created_by)
VALUES ('demo-event-0001', 'demo-group-0001', 'Demo Meetup', 'A sample event for testing RSVP responses.', '2030-01-15 10:00:00', '1000000000000001');

INSERT INTO event_responses (event_id, user_id, response)
VALUES ('demo-event-0001', '1000000000000002', 'going');

INSERT INTO messages (id, sender_id, recipient_id, content)
VALUES ('demo-message-0001', '1000000000000001', '1000000000000002', 'Welcome to the demo chat!');

INSERT INTO group_messages (id, group_id, sender_id, content)
VALUES ('demo-group-message-0001', 'demo-group-0001', '1000000000000002', 'Hello from the demo group.');

INSERT INTO notifications (id, user_id, type, payload)
VALUES ('demo-notification-0001', '1000000000000001', 'group_event', '{"group_id":"demo-group-0001","event_id":"demo-event-0001"}');
