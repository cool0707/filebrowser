// Receives the files another app shares with the installed web app. The system sends them as
// a form POST to "share-target", the only URL in the scope of this worker: the rest of the app
// runs without it. The files wait in IndexedDB until the app reads them (src/utils/shareTarget.ts),
// so they survive a login on the way.
const DB_NAME = "filebrowser-share-target";
const STORE = "shares";

function openDatabase() {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(DB_NAME, 1);
    request.onupgradeneeded = () => request.result.createObjectStore(STORE);
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
  });
}

async function saveFiles(id, files) {
  const db = await openDatabase();
  try {
    await new Promise((resolve, reject) => {
      const transaction = db.transaction(STORE, "readwrite");
      const store = transaction.objectStore(STORE);
      // Files of an earlier share that nobody picked up
      store.clear();
      store.put(files, id);
      transaction.oncomplete = () => resolve();
      transaction.onerror = () => reject(transaction.error);
      transaction.onabort = () => reject(transaction.error);
    });
  } finally {
    db.close();
  }
}

async function receive(request) {
  // Next to "share-target", so it works below any base URL
  const target = new URL("receive", self.registration.scope);
  try {
    const form = await request.formData();
    const files = form.getAll("files").filter((entry) => entry instanceof File);
    if (files.length > 0) {
      const id = crypto.randomUUID();
      await saveFiles(id, files);
      target.searchParams.set("id", id);
    }
  } catch (error) {
    // Without an id the app says that nothing arrived
    console.error("Could not receive the shared files:", error);
  }
  return Response.redirect(target.href, 303);
}

self.addEventListener("fetch", (event) => {
  const { pathname } = new URL(event.request.url);
  if (event.request.method === "POST" && pathname === new URL(self.registration.scope).pathname) {
    event.respondWith(receive(event.request));
  }
});
