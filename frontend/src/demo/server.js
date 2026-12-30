/**
 * The demo's copy of the Go API. It follows the same visibility and membership rules, but
 * everyone lives in this browser, so you can switch between people and see both sides.
 */
const KEY = "social-network.demo.v1";
const MINUTE = 60000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;
const [ALICE, BOB, CAROL, DAVID] = ["1000000000000001", "1000000000000002", "1000000000000003", "1000000000000004"];

export class DemoError extends Error {
  constructor(status, message, code = "request_error") {
    super(message);
    this.status = status;
    this.code = code;
  }
}
const fail = (status, message, code) => {
  throw new DemoError(status, message, code);
};

function seed() {
  const ago = (ms) => new Date(Date.now() - ms).toISOString();
  const person = (id, first_name, last_name, nickname, about_me, is_public) => ({
    id, first_name, last_name, nickname, about_me, is_public, email: `${nickname}@example.com`,
    date_of_birth: "1998-04-12T00:00:00Z", avatar_path: "", created_at: ago(90 * DAY),
  });
  const post = (id, author, content, privacy, when, extra = {}) => ({
    id, author_id: author, content, privacy, image_path: "", group_id: "", audience: [], created_at: ago(when), ...extra,
  });
  return {
    me: null,
    next: 100,
    users: [
      person(ALICE, "Alice", "Otieno", "alice", "Frontend enthusiast. Currently learning Go.", true),
      person(BOB, "Bob", "Omondi", "bob", "Backend developer. Follow requests only.", false),
      person(CAROL, "Carol", "Achieng", "carol", "Community builder in Kisumu.", true),
      person(DAVID, "David", "Wekesa", "david", "Maths tutor and weekend cyclist.", true),
    ],
    follows: [
      { from: ALICE, to: BOB, status: "accepted" },
      { from: CAROL, to: BOB, status: "pending" },
      { from: BOB, to: CAROL, status: "accepted" },
      { from: ALICE, to: CAROL, status: "accepted" },
      { from: CAROL, to: ALICE, status: "accepted" },
      { from: DAVID, to: ALICE, status: "accepted" },
    ],
    posts: [
      post(1, ALICE, "Finally got WebSockets working in our chat. Messages arrive before I can blink.", "public", 6 * DAY),
      post(2, BOB, "Reminder to self: write the migration down file before the up file breaks something.", "almost_private", 4 * DAY),
      post(3, CAROL, "We need two more people to run the study table on Saturday. Any takers?", "public", 2 * DAY),
      post(4, DAVID, "Cycled to Dunga Beach and back before class. Legs are not speaking to me.", "public", 26 * HOUR),
      post(5, ALICE, "Carol, I booked the room for Saturday. Don't tell the others until it's confirmed.", "private", 5 * HOUR, { audience: [CAROL] }),
      post(6, CAROL, "Slides from last week are ready. Ask here if anything is unclear.", "public", 22 * HOUR, { group_id: "study-table" }),
    ],
    reactions: [[1, BOB], [1, CAROL], [1, DAVID], [3, ALICE], [4, ALICE], [4, CAROL]],
    comments: [
      { id: 1, post_id: 1, author_id: CAROL, content: "The typing speed on this thing is a problem for me personally.", image_path: "", created_at: ago(6 * DAY - HOUR) },
      { id: 2, post_id: 3, author_id: ALICE, content: "I can do the morning.", image_path: "", created_at: ago(2 * DAY - 2 * HOUR) },
      { id: 3, post_id: 3, author_id: DAVID, content: "Count me in for the afternoon.", image_path: "", created_at: ago(2 * DAY - 3 * HOUR) },
    ],
    groups: [
      { id: "study-table", title: "Saturday study table", description: "We meet every Saturday to work through exercises together.", image_path: "", privacy: "private", creator_id: CAROL, created_at: ago(40 * DAY) },
      { id: "kisumu-cyclists", title: "Kisumu cyclists", description: "Early rides, slow pace, good breakfast.", image_path: "", privacy: "public", creator_id: DAVID, created_at: ago(20 * DAY) },
    ],
    members: [
      { group_id: "study-table", user_id: CAROL, role: "creator", joined_at: ago(40 * DAY) },
      { group_id: "study-table", user_id: ALICE, role: "member", joined_at: ago(38 * DAY) },
      { group_id: "kisumu-cyclists", user_id: DAVID, role: "creator", joined_at: ago(20 * DAY) },
      { group_id: "kisumu-cyclists", user_id: BOB, role: "member", joined_at: ago(12 * DAY) },
    ],
    invitations: [],
    events: [
      { id: "event-1", group_id: "study-table", title: "Exam practice", description: "Bring last year's paper and a charger.", event_time: new Date(Date.now() + 3 * DAY).toISOString(), created_by: CAROL, created_at: ago(3 * DAY) },
    ],
    rsvps: [{ event_id: "event-1", user_id: CAROL, response: "going" }],
    messages: [
      { id: "m1", sender_id: ALICE, recipient_id: BOB, content: "Did the migration run in the end?", created_at: ago(3 * HOUR) },
      { id: "m2", sender_id: BOB, recipient_id: ALICE, content: "Second try. I had the tables in the wrong order.", created_at: ago(3 * HOUR - 4 * MINUTE) },
      { id: "m3", sender_id: CAROL, recipient_id: ALICE, content: "Is the room confirmed?", created_at: ago(40 * MINUTE) },
    ],
    groupMessages: [
      { id: "g1", group_id: "study-table", sender_id: CAROL, content: "Who is bringing the extension cable?", created_at: ago(8 * HOUR) },
      { id: "g2", group_id: "study-table", sender_id: ALICE, content: "I have one.", created_at: ago(8 * HOUR - 6 * MINUTE) },
    ],
    notifications: [
      { id: "n1", user_id: BOB, type: "follow_request", payload: JSON.stringify({ from_user_id: CAROL }), is_read: false, created_at: ago(DAY) },
      { id: "n2", user_id: ALICE, type: "group_event", payload: JSON.stringify({ group_id: "study-table", group_title: "Saturday study table", event_id: "event-1" }), is_read: false, created_at: ago(3 * DAY) },
    ],
  };
}

let db = null;
function data() {
  if (db) return db;
  try {
    db = JSON.parse(localStorage.getItem(KEY));
  } catch {
    db = null;
  }
  db ??= seed();
  return db;
}
function save() {
  try {
    localStorage.setItem(KEY, JSON.stringify(db));
  } catch {
    // Private window, or the pictures filled the storage: keep going in memory.
  }
}
export function resetDemo() {
  db = seed();
  save();
}
export const demoPeople = () => data().users.slice(0, 4);
export function switchTo(id) {
  data().me = id;
  save();
}

const now = () => new Date().toISOString();
const newId = () => String((data().next += 1));
const newest = (a, b) => b.created_at.localeCompare(a.created_at);
const oldest = (a, b) => a.created_at.localeCompare(b.created_at);
const byId = (list, id, name) => list.find((item) => String(item.id) === String(id)) || fail(404, `${name} not found`);
const user = (id) => byId(data().users, id, "user");
const profile = (id) => {
  const { id: userId, first_name, last_name, nickname, avatar_path, is_public } = user(id);
  return { id: userId, first_name, last_name, nickname, avatar_path, is_public, is_private: !is_public };
};
const fullName = (id) => `${user(id).first_name} ${user(id).last_name}`;
const follows = (from, to, status = "accepted") =>
  data().follows.some((f) => f.from === from && f.to === to && f.status === status);
const membership = (group, id) => data().members.find((m) => m.group_id === group && m.user_id === id);
const needMember = (group, me) => membership(group, me) || fail(403, "group membership required");
const isAdmin = (group, id) => ["creator", "admin"].includes(membership(group, id)?.role);

function readFile(file) {
  if (!file || !file.size) return Promise.resolve("");
  if (!["image/jpeg", "image/png", "image/gif"].includes(file.type)) fail(400, "Use a JPEG, PNG or GIF.");
  if (file.size > 1_500_000) fail(400, "That picture is too big for the demo. Use one under 1.5 MB.");
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result);
    reader.onerror = () => reject(new DemoError(400, "That picture couldn't be read."));
    reader.readAsDataURL(file);
  });
}
const text = (value, max, message) => {
  const clean = String(value ?? "").trim();
  return clean && clean.length <= max ? clean : fail(400, message);
};

// Live updates go to the person using this tab.
const listeners = new Set();
const emit = (type, payload, to) => {
  if (to.includes(data().me)) setTimeout(() => listeners.forEach((listener) => listener({ type, data: payload })), 60);
};
function notify(userId, type, payload) {
  const notification = { id: newId(), user_id: userId, type, payload: JSON.stringify(payload), is_read: false, created_at: now() };
  data().notifications.push(notification);
  emit("notification", notification, [userId]);
}

function canSee(post, me) {
  if (post.author_id === me) return true;
  if (post.group_id) return Boolean(membership(post.group_id, me));
  if (post.privacy === "public") return true;
  if (post.privacy === "almost_private") return follows(me, post.author_id);
  return post.audience.includes(me);
}
const showPost = (post, me) => ({
  ...post,
  audience: undefined,
  author: profile(post.author_id),
  reaction_count: data().reactions.filter(([id]) => id === post.id).length,
  user_reacted: data().reactions.some(([id, by]) => id === post.id && by === me),
  comment_count: data().comments.filter((c) => c.post_id === post.id).length,
});
function visiblePost(id, me) {
  const post = byId(data().posts, id, "post");
  return canSee(post, me) ? post : fail(404, "post not found");
}
const showComment = (comment) => ({ ...comment, author: profile(comment.author_id) });
const showGroup = (group, me) => ({
  ...group,
  member_count: data().members.filter((m) => m.group_id === group.id).length,
  is_member: Boolean(membership(group.id, me)),
  is_pending: data().invitations.some((i) => i.group_id === group.id && i.invited_user_id === me && i.type === "join_request" && i.status === "pending"),
});
const showGroupMessage = (m) => ({ ...m, sender_name: fullName(m.sender_id), avatar_path: user(m.sender_id).avatar_path });
const showEvent = (event, me) => ({
  ...event,
  going_count: data().rsvps.filter((r) => r.event_id === event.id && r.response === "going").length,
  user_response: data().rsvps.find((r) => r.event_id === event.id && r.user_id === me)?.response,
});

function sendPrivate(me, recipient_id, content) {
  if (!follows(me, recipient_id) && !follows(recipient_id, me)) fail(403, "private chat requires one user to follow the other");
  const message = { id: newId(), sender_id: me, recipient_id, content: text(content, 5000, "message content must contain 1 to 5000 characters"), created_at: now() };
  data().messages.push(message);
  return message;
}
function sendGroup(me, group_id, content) {
  needMember(group_id, me);
  const message = { id: newId(), group_id, sender_id: me, content: text(content, 5000, "message content must contain 1 to 5000 characters"), created_at: now() };
  data().groupMessages.push(message);
  return showGroupMessage(message);
}

// Each route gets (signed-in user's id, ids from the address, body, query).
const routes = [
  ["GET", "profile/me", (me) => ({ data: me ? user(me) : fail(401, "authentication required") })],
  ["POST", "login", (_, __, body) => {
    const found = data().users.find((u) => u.email === String(body.email).trim().toLowerCase());
    if (!found || body.password !== (found.password || "password")) fail(401, "Incorrect email or password.", "invalid_credentials");
    data().me = found.id;
    const { password, ...safe } = found;
    return { data: safe };
  }],
  ["POST", "logout", () => { data().me = null; return { status: "ok" }; }],
  ["POST", "register", async (_, __, form) => {
    const email = text(form.get("email"), 200, "Enter your email.").toLowerCase();
    if (data().users.some((u) => u.email === email)) fail(409, "That email already has an account.", "email_taken");
    const id = `1${String(Date.now()).padStart(15, "0")}`;
    const created = {
      id, email, password: form.get("password"), is_public: true, created_at: now(),
      first_name: text(form.get("first_name"), 60, "Enter your first name."), last_name: text(form.get("last_name"), 60, "Enter your last name."),
      nickname: form.get("nickname") || "", about_me: form.get("about_me") || "", date_of_birth: form.get("dob") || form.get("date_of_birth") || now(),
      avatar_path: await readFile(form.get("avatar")),
    };
    data().users.push(created);
    data().me = id;
    const { password, ...safe } = created;
    return { data: safe };
  }],
  ["GET", "profile/search", (me, _, __, query) => {
    const q = (query.get("q") || "").toLowerCase();
    return { users: data().users.filter((u) => u.id !== me && `${u.first_name} ${u.last_name} ${u.nickname}`.toLowerCase().includes(q)).map((u) => profile(u.id)) };
  }],
  ["PATCH", "profile/visibility", (me, _, body) => { user(me).is_public = body.is_public; return { is_public: body.is_public }; }],
  ["GET", "profile/:id", (me, [id]) => {
    const { password, ...found } = user(id);
    if (id !== me && !found.is_public && !follows(me, id)) fail(403, "this profile is private");
    const people = (list, key) => list.map((f) => profile(f[key]));
    return {
      ...found, is_private: !found.is_public,
      followers: people(data().follows.filter((f) => f.to === id && f.status === "accepted"), "from"),
      following: people(data().follows.filter((f) => f.from === id && f.status === "accepted"), "to"),
      pending_followers: id === me ? people(data().follows.filter((f) => f.to === id && f.status === "pending"), "from") : [],
      posts: data().posts.filter((p) => p.author_id === id && canSee(p, me)).sort(newest).map((p) => showPost(p, me)),
    };
  }],

  ["GET", "feed", (me) => data().posts.filter((p) => !p.group_id && canSee(p, me)).sort(newest).map((p) => showPost(p, me))],
  ["POST", "posts", async (me, _, form) => {
    const content = String(form.get("content") || "").trim();
    const image_path = await readFile(form.get("image"));
    if (!content && !image_path) fail(400, "post must have content or an image");
    const group_id = form.get("group_id") || "";
    if (group_id) needMember(group_id, me);
    const audience = form.getAll("audience").map(String);
    if (audience.some((id) => !follows(id, me))) fail(400, "private post audience must contain your followers");
    const post = { id: Number(newId()), author_id: me, content, image_path, group_id, audience, privacy: group_id ? "public" : form.get("privacy"), created_at: now() };
    data().posts.push(post);
    return showPost(post, me);
  }],
  ["GET", "posts/:id/reactions", (me, [id]) => {
    const { reaction_count, user_reacted } = showPost(visiblePost(id, me), me);
    return { reaction_count, user_reacted };
  }],
  ["POST", "posts/:id/reactions", (me, [id]) => {
    const post = visiblePost(id, me);
    if (!data().reactions.some(([p, by]) => p === post.id && by === me)) data().reactions.push([post.id, me]);
    return { user_reacted: true };
  }],
  ["DELETE", "posts/:id/reactions", (me, [id]) => {
    data().reactions = data().reactions.filter(([p, by]) => !(String(p) === id && by === me));
    return { user_reacted: false };
  }],
  ["GET", "posts/:id/comments/count", (me, [id]) => ({ comment_count: showPost(visiblePost(id, me), me).comment_count })],
  ["GET", "posts/:id/comments", (me, [id]) => {
    const post = visiblePost(id, me);
    const comments = data().comments.filter((c) => c.post_id === post.id).sort(oldest).map(showComment);
    return { comments, comment_count: comments.length };
  }],
  ["POST", "posts/:id/comments", async (me, [id], form) => {
    const post = visiblePost(id, me);
    const content = String(form.get("content") || "").trim();
    const image_path = await readFile(form.get("image"));
    if (!content && !image_path) fail(400, "comment must have content or an image");
    const comment = { id: Number(newId()), post_id: post.id, author_id: me, content, image_path, created_at: now() };
    data().comments.push(comment);
    return showComment(comment);
  }],
  ["PATCH", "comments/:id", (me, [id], body) => {
    const comment = data().comments.find((c) => String(c.id) === id && c.author_id === me) || fail(404, "comment not found or not owned by you");
    comment.content = text(body.content, 5000, "comment must contain 1 to 5000 characters");
    return showComment(comment);
  }],
  ["DELETE", "comments/:id", (me, [id]) => {
    const comment = data().comments.find((c) => String(c.id) === id && c.author_id === me) || fail(404, "comment not found or not owned by you");
    data().comments = data().comments.filter((c) => c !== comment);
    return { deleted: true };
  }],

  ["POST", "follow/:id", (me, [id]) => {
    if (id === me) fail(400, "cannot follow yourself");
    const existing = data().follows.find((f) => f.from === me && f.to === id);
    if (existing) return { status: existing.status };
    const status = user(id).is_public ? "accepted" : "pending";
    data().follows.push({ from: me, to: id, status });
    if (status === "pending") notify(id, "follow_request", { from_user_id: me });
    return { status };
  }],
  ["DELETE", "follow/:id", (me, [id]) => { data().follows = data().follows.filter((f) => !(f.from === me && f.to === id)); return { status: "unfollowed" }; }],
  ["POST", "follow/:id/:action", (me, [id, action]) => {
    const request = data().follows.find((f) => f.from === id && f.to === me && f.status === "pending") || fail(404, "no pending request from this user");
    if (action === "decline") {
      data().follows = data().follows.filter((f) => f !== request);
      return { status: "declined" };
    }
    request.status = "accepted";
    notify(id, "follow_accepted", { from_user_id: me });
    return { status: "accepted" };
  }],

  ["GET", "notifications", (me) => ({ notifications: data().notifications.filter((n) => n.user_id === me).sort(newest) })],
  ["PATCH", "notifications/read-all", (me) => { data().notifications.forEach((n) => { if (n.user_id === me) n.is_read = true; }); return { status: "ok" }; }],
  ["PATCH", "notifications/:id/read", (me, [id]) => { byId(data().notifications, id, "notification").is_read = true; return { status: "ok" }; }],

  ["GET", "groups", (me) => ({ groups: [...data().groups].sort(newest).map((g) => showGroup(g, me)) })],
  ["POST", "groups", async (me, _, form) => {
    const group = {
      id: `group-${newId()}`, creator_id: me, created_at: now(), privacy: form.get("privacy") === "private" ? "private" : "public",
      title: text(form.get("title"), 150, "Give the group a title under 150 characters."),
      description: text(form.get("description"), 2000, "Give the group a description."), image_path: await readFile(form.get("image")),
    };
    data().groups.push(group);
    data().members.push({ group_id: group.id, user_id: me, role: "creator", joined_at: now() });
    return showGroup(group, me);
  }],
  ["GET", "groups/invitations", (me) => ({
    invitations: data().invitations
      .filter((i) => i.status === "pending" && (i.type === "invite" ? i.invited_user_id === me : isAdmin(i.group_id, me)))
      .map((i) => ({ ...i, group_title: byId(data().groups, i.group_id, "group").title, actor_name: fullName(i.type === "invite" ? i.invited_by : i.invited_user_id) })),
  })],
  ["PATCH", "groups/invitations/:id", (me, [id], { action }) => {
    const invitation = data().invitations.find((i) => i.id === id && i.status === "pending") || fail(404, "pending invitation/request not found");
    const allowed = invitation.type === "invite" ? invitation.invited_user_id === me : isAdmin(invitation.group_id, me);
    if (!allowed) fail(403, "you cannot decide this invitation or request");
    invitation.status = action === "accept" ? "accepted" : "declined";
    if (action === "accept" && !membership(invitation.group_id, invitation.invited_user_id)) {
      data().members.push({ group_id: invitation.group_id, user_id: invitation.invited_user_id, role: "member", joined_at: now() });
    }
    if (invitation.type === "join_request") {
      notify(invitation.invited_user_id, `group_join_request_${invitation.status}`, { group_id: invitation.group_id, group_title: byId(data().groups, invitation.group_id, "group").title });
    }
    return { status: invitation.status };
  }],
  ["GET", "groups/:id", (me, [id]) => {
    const { member_count, is_member, is_pending, ...group } = showGroup(byId(data().groups, id, "group"), me);
    return { group, member_count, is_member, is_pending };
  }],
  ["PATCH", "groups/:id", (me, [id], body) => {
    if (!isAdmin(id, me)) fail(403, "admin membership required");
    Object.assign(byId(data().groups, id, "group"), {
      title: text(body.title, 150, "Give the group a title."), description: text(body.description, 2000, "Give the group a description."),
      privacy: body.privacy === "private" ? "private" : "public",
    });
    return { status: "updated" };
  }],
  ["GET", "groups/:id/members", (me, [id]) => {
    needMember(id, me);
    return { members: data().members.filter((m) => m.group_id === id).map((m) => ({ ...m, user: profile(m.user_id) })) };
  }],
  ["DELETE", "groups/:id/membership", (me, [id]) => {
    needMember(id, me);
    const admins = data().members.filter((m) => m.group_id === id && isAdmin(id, m.user_id));
    if (isAdmin(id, me) && admins.length === 1) fail(409, "You're the only admin. Make someone else an admin before you leave.");
    data().members = data().members.filter((m) => !(m.group_id === id && m.user_id === me));
    return { status: "left" };
  }],
  ["PATCH", "groups/:id/members/:member", (me, [id, member], { action }) => {
    if (!isAdmin(id, me)) fail(403, "admin membership required");
    if (member === me) fail(409, "you cannot manage your own membership");
    if (action === "remove") data().members = data().members.filter((m) => !(m.group_id === id && m.user_id === member));
    else needMember(id, member).role = action === "promote" ? "admin" : "member";
    return { status: "updated" };
  }],
  ["POST", "groups/:id/invite", (me, [id], { user_id }) => {
    needMember(id, me);
    if (membership(id, user_id)) fail(409, "user is already a member");
    if (data().invitations.some((i) => i.group_id === id && i.invited_user_id === user_id && i.status === "pending")) fail(409, "a pending invitation already exists");
    const invitation = { id: `invite-${newId()}`, group_id: id, invited_by: me, invited_user_id: user_id, type: "invite", status: "pending", created_at: now() };
    data().invitations.push(invitation);
    notify(user_id, "group_invitation", { group_id: id, group_title: byId(data().groups, id, "group").title, invited_by: me, invited_by_name: fullName(me), invitation_id: invitation.id });
    return invitation;
  }],
  ["POST", "groups/:id/join", (me, [id]) => {
    const group = byId(data().groups, id, "group");
    if (membership(id, me)) fail(409, "you are already a member");
    if (group.privacy === "public") {
      data().members.push({ group_id: id, user_id: me, role: "member", joined_at: now() });
      return { status: "joined" };
    }
    if (showGroup(group, me).is_pending) fail(409, "a pending join request already exists");
    const request = { id: `invite-${newId()}`, group_id: id, invited_by: me, invited_user_id: me, type: "join_request", status: "pending", created_at: now() };
    data().invitations.push(request);
    notify(group.creator_id, "group_join_request", { group_id: id, group_title: group.title, requested_by: me, requested_by_name: fullName(me), request_id: request.id });
    return { request_id: request.id, status: "pending" };
  }],
  ["GET", "groups/:id/posts", (me, [id]) => { needMember(id, me); return data().posts.filter((p) => p.group_id === id).sort(newest).map((p) => showPost(p, me)); }],
  ["GET", "groups/:id/events", (me, [id]) => { needMember(id, me); return { events: data().events.filter((e) => e.group_id === id).map((e) => showEvent(e, me)) }; }],
  ["POST", "groups/:id/events", (me, [id], body) => {
    needMember(id, me);
    const event = { id: `event-${newId()}`, group_id: id, created_by: me, created_at: now(), event_time: body.event_time, title: text(body.title, 150, "Give the event a title."), description: text(body.description, 2000, "Say what the event is about.") };
    data().events.push(event);
    const { title } = byId(data().groups, id, "group");
    data().members.filter((m) => m.group_id === id && m.user_id !== me).forEach((m) => notify(m.user_id, "group_event", { group_id: id, group_title: title, event_id: event.id }));
    return showEvent(event, me);
  }],
  ["POST", "events/:id/rsvp", (me, [id], { response }) => {
    needMember(byId(data().events, id, "event").group_id, me);
    data().rsvps = [...data().rsvps.filter((r) => !(r.event_id === id && r.user_id === me)), { event_id: id, user_id: me, response }];
    return { response };
  }],

  ["GET", "chat/people", (me) => {
    const last = (id) => data().messages.filter((m) => [m.sender_id, m.recipient_id].includes(me) && [m.sender_id, m.recipient_id].includes(id)).sort(newest)[0];
    return {
      people: data().users
        .filter((u) => u.id !== me && (follows(me, u.id) || follows(u.id, me)))
        .map((u) => ({ ...profile(u.id), last_message: last(u.id)?.content || "", last_message_at: last(u.id)?.created_at || "" }))
        .sort((a, b) => b.last_message_at.localeCompare(a.last_message_at)),
    };
  }],
  ["GET", "chat/private/:id", (me, [id]) => ({ messages: data().messages.filter((m) => (m.sender_id === me && m.recipient_id === id) || (m.sender_id === id && m.recipient_id === me)).sort(oldest) })],
  ["POST", "chat/private", (me, _, body) => sendPrivate(me, String(body.recipient_id), body.content)],
  ["GET", "chat/groups/:id", (me, [id]) => { needMember(id, me); return { messages: data().groupMessages.filter((m) => m.group_id === id).sort(oldest).map(showGroupMessage) }; }],
  ["POST", "chat/groups/:id", (me, [id], body) => sendGroup(me, id, body.content)],
].map(([method, path, handler]) => ({ method, handler, pattern: new RegExp(`^${path.replace(/:\w+/g, "([^/]+)")}$`) }));

const OPEN_TO_ALL = /^(login|logout|register|profile\/me)$/;

export async function demoRequest(address, { method = "GET", body } = {}) {
  const [path, search] = address.replace(/^\/api\//, "").split("?");
  const me = data().me;
  if (!me && !OPEN_TO_ALL.test(path)) fail(401, "authentication required");
  for (const route of routes) {
    const match = route.method === method && path.match(route.pattern);
    if (match) {
      const input = typeof body === "string" ? JSON.parse(body) : body;
      const result = await route.handler(me, match.slice(1), input, new URLSearchParams(search));
      save();
      return structuredClone(result);
    }
  }
  return fail(404, "not found");
}

/** Behaves like the WebSocket the app opens after sign-in. */
export function createDemoSocket({ onMessage, onOpen, onClose }) {
  listeners.add(onMessage);
  setTimeout(() => onOpen?.(), 0);
  return {
    readyState: 1,
    send(raw) {
      const message = JSON.parse(raw);
      const me = data().me;
      const sent = message.type === "group_message" ? sendGroup(me, message.group_id, message.content) : sendPrivate(me, message.recipient_id, message.content);
      save();
      emit(message.type, sent, [me]);
    },
    close() {
      listeners.delete(onMessage);
      onClose?.();
    },
  };
}
