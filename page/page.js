// Library Card. Everything from Fablarr is put on the page as text, never as HTML.
const $ = (id) => document.getElementById(id);
const KINDS = { audiobook: "Audiobook", ebook: "Ebook" };
const STATES = {
  waiting: "waiting for approval",
  looking: "looking for it",
  downloading: "on its way",
  available: "in the library",
  declined: "declined",
};
let me = { canAsk: false, limit: null };
let books = [];

function el(tag, props = {}, ...children) {
  const node = Object.assign(document.createElement(tag), props);
  // Some ad blockers break if they see plain text being added, so it goes in as text nodes.
  node.append(...children.filter(Boolean).map((c) => (c instanceof Node ? c : document.createTextNode(c))));
  return node;
}

const date = new Intl.DateTimeFormat([], { month: "long", day: "numeric" }).format;

function say(text, problem = false) {
  $("message").textContent = text;
  $("message").className = problem ? "problem" : "";
}

/** Says whose page this is, so the plugin can tell if someone else has signed in since. */
async function call(path, options, query = {}) {
  let res;
  try {
    res = await fetch(`${path}?${new URLSearchParams({ ...query, person: document.body.dataset.person })}`, options);
  } catch {
    throw new Error("Can't reach Silo. Check your connection.");
  }
  if (res.status === 401) throw new Error("This page has timed out. Go back to Silo and open Library Card again.");
  const answer = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(answer.error ?? "Something went wrong. Try again later.");
  return answer;
}

/** Errors made in this file are written for people. The browser's own aren't. */
const reason = (e) => (e.constructor === Error ? e.message : "This page ran into a problem. Reload it and try again.");

/** Runs what a button does, and keeps it from being pressed twice. */
async function press(button, action) {
  button.disabled = true;
  try {
    await action();
  } catch (e) {
    say(reason(e), true);
  }
  button.disabled = false;
}

function cover(book) {
  const letter = book.title.replace(/^(the|an?) /i, "").charAt(0).toUpperCase();
  const box = el("div", { className: "cover", ariaHidden: "true" }, letter);
  if (book.cover?.startsWith("https://")) {
    const img = el("img", { src: book.cover, alt: "", loading: "lazy" });
    img.onerror = () => box.replaceChildren(letter);
    box.replaceChildren(img);
  }
  return box;
}

function showMe() {
  const { name, canAsk, limit } = me;
  $("name").textContent = name;
  $("stamps").replaceChildren(
    ...Array.from({ length: limit?.max ?? 0 }, (_, i) => el("i", { className: i < limit.max - limit.left ? "used" : "" })),
  );
  let text = "Ask for as many books as you like.";
  if (!canAsk) text = "You can't ask for books yet. Ask the server's admin.";
  else if (limit?.left) text = `${limit.left} of ${limit.max} requests left`;
  else if (limit?.nextAt) text = `No requests left. The next one frees up ${date(limit.nextAt)}.`;
  else if (limit) text = "No requests left.";
  $("left").textContent = text;
}

/** One line per kind: where it is, or a button to ask for it. */
function choice(book, kind) {
  const at = book[kind];
  const name = KINDS[kind];
  const state = at && el("span", { className: `state ${at.status}` }, `${name}: ${STATES[at.status]}`);
  if (!me.canAsk || (at && (at.mine || at.status === "available"))) return state && el("div", {}, state);

  const label = at ? "Follow" : `Ask for ${kind}`;
  const button = el("button", { type: "button", ariaLabel: `${label}: ${book.title}${at ? `, ${kind}` : ""}` }, label);
  button.disabled = !at && me.limit?.left === 0;
  button.onclick = () => press(button, async () => {
    const answer = await call("api/requests", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ bookId: book.id, kind }),
    });
    book[kind] = { status: answer.request.status, mine: true };
    done(answer.me, `${name} of ${book.title}: ${STATES[answer.request.status]}.`);
  });
  return el("div", {}, state, button);
}

/** All results, or only those that suit the kind chosen under the search box. */
function showBooks() {
  const only = document.querySelector("#show :checked").value;
  const shown = books.filter((b) => !only || b.kinds.includes(only));
  $("no-match").hidden = shown.length > 0 || !books.length;
  $("no-match").textContent = `No ${only === "ebook" ? "ebooks" : "audiobooks"} in these results. All Results has ${books.length}.`;
  $("books").replaceChildren(...shown.map((b) => {
    // The count is left out for a book between two others, such as 2.5.
    const of = Number.isInteger(Number(b.seriesNo)) && b.seriesTotal > 1 && b.seriesNo <= b.seriesTotal ? ` of ${b.seriesTotal}` : "";
    const about = [b.series, b.series && b.seriesNo && `Book ${b.seriesNo}${of}`, b.year].filter(Boolean).join(", ");
    return el("li", {},
      cover(b),
      el("div", {},
        el("h3", {}, b.title),
        el("p", { className: "soft" }, b.authors.join(", ")),
        about && el("p", { className: "soft" }, about),
        only !== "ebook" && b.narrators.length > 0 && el("p", { className: "soft" }, `Read by ${b.narrators.slice(0, 3).join(", ")}`)),
      el("div", { className: "actions" }, ...Object.keys(KINDS).filter((kind) => !only || kind === only).map((kind) => choice(b, kind))));
  }));
}

function showRequests(requests) {
  $("none").hidden = requests.length > 0;
  $("requests").replaceChildren(...requests.map((r) => {
    const button = r.canWithdraw && el("button", { type: "button", ariaLabel: `Withdraw ${r.title}, ${r.kind}` }, "Withdraw");
    if (button) button.onclick = () => press(button, async () => {
      const answer = await call(`api/requests/${r.id}`, { method: "DELETE" });
      done(answer.me, `${r.title} withdrawn.`);
      if (!$("results").hidden) search(searched).catch(() => {}); // it can be asked for again
    });
    return el("li", {},
      cover(r),
      el("div", {},
        el("h3", {}, r.title),
        el("p", { className: "soft" }, r.authors.join(", ")),
        el("p", { className: "soft" }, `${KINDS[r.kind]}, asked for on ${date(r.askedAt)}`),
        r.reason && el("p", { className: "soft" }, r.reason)),
      el("div", { className: "actions" }, el("div", {},
        el("span", { className: `state ${r.status}` }, STATES[r.status].replace(/^./, (c) => c.toUpperCase())), button)));
  }));
}

let shown = "";
async function load() {
  const answer = await call("api/requests");
  // Redrawing only when something changed keeps the keyboard's place on the page.
  if (JSON.stringify(answer) === shown) return;
  shown = JSON.stringify(answer);
  me = answer.me;
  showMe();
  showBooks();
  showRequests(answer.requests);
}

/** After asking or withdrawing. That worked, whatever happens to the refresh. */
function done(now, text) {
  me = now;
  showMe();
  showBooks();
  say(text);
  load().catch(() => {});
}

let searched = "";
let searches = 0;
/** Shows what's found, unless the search was cleared or overtaken meanwhile. Says whether it did. */
async function search(q) {
  const mine = ++searches;
  const answer = await call("api/find", {}, { q });
  if (mine !== searches) return false;
  books = answer.books;
  searched = q;
  showBooks();
  $("results").hidden = false;
  return true;
}

$("search").onsubmit = (event) => {
  event.preventDefault();
  say("Searching…");
  press(event.submitter, async () => {
    if (await search($("q").value)) say(books.length ? "" : "No books found. Try fewer words, or just the author.");
  });
};
$("show").onchange = showBooks;
$("clear").onclick = () => {
  searches++;
  $("results").hidden = true;
  $("q").value = "";
  $("q").focus();
  say("");
};

let lost = false;
async function refresh() {
  try {
    await load();
    if (lost) say("");
    lost = false;
  } catch (e) {
    lost = true;
    say(reason(e), true);
  }
}
refresh();
// Silo signs a plugin page out after five quiet minutes, so this also keeps it signed in.
setInterval(refresh, 60_000);
