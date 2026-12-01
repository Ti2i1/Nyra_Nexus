"""Durable task queue, attempt journal, and project memory."""

from contextlib import contextmanager
import fcntl
import json
import os
import sqlite3
import time


class Store:
    def __init__(self, directory, project):
        directory.mkdir(mode=0o700, parents=True, exist_ok=True)
        if directory.stat().st_uid != os.getuid() or directory.stat().st_mode & 0o077:
            raise ValueError("State directory must be owned by the operator with mode 0700")
        self.directory = directory
        self.db = sqlite3.connect(directory / "nexus.sqlite3", timeout=10)
        self.db.row_factory = sqlite3.Row
        self.db.executescript("""
            PRAGMA journal_mode = WAL;
            PRAGMA synchronous = FULL;
            PRAGMA foreign_keys = ON;
            CREATE TABLE IF NOT EXISTS metadata (key TEXT PRIMARY KEY, value TEXT NOT NULL);
            CREATE TABLE IF NOT EXISTS tasks (
                id INTEGER PRIMARY KEY,
                title TEXT NOT NULL,
                title_key TEXT UNIQUE NOT NULL,
                description TEXT NOT NULL,
                status TEXT NOT NULL,
                attempts INTEGER NOT NULL DEFAULT 0,
                ready_at REAL NOT NULL DEFAULT 0,
                base TEXT,
                candidate TEXT,
                result TEXT
            );
            CREATE TABLE IF NOT EXISTS task_dependencies (
                task INTEGER NOT NULL REFERENCES tasks(id),
                prerequisite INTEGER NOT NULL REFERENCES tasks(id),
                CHECK (prerequisite < task),
                PRIMARY KEY (task, prerequisite)
            );
            CREATE INDEX IF NOT EXISTS dependents ON task_dependencies(prerequisite, task);
            CREATE TABLE IF NOT EXISTS events (
                id INTEGER PRIMARY KEY,
                time REAL NOT NULL,
                task INTEGER REFERENCES tasks(id),
                attempt INTEGER,
                kind TEXT NOT NULL,
                detail TEXT NOT NULL,
                data TEXT NOT NULL
            );
            CREATE INDEX IF NOT EXISTS events_task ON events(task, id);
            CREATE INDEX IF NOT EXISTS events_kind ON events(kind, id);
            CREATE TABLE IF NOT EXISTS reservations (
                key TEXT PRIMARY KEY, at REAL NOT NULL
            );
        """)
        with self.db:
            self.db.execute("INSERT OR IGNORE INTO metadata VALUES ('project', ?)", (str(project),))
            if self.db.execute("SELECT value FROM metadata WHERE key='project'").fetchone()[0] != str(project):
                raise ValueError("State belongs to a different project")

    def __enter__(self):
        return self

    def __exit__(self, *exc):
        self.db.close()

    @contextmanager
    def worker_lock(self):
        with (self.directory / "worker.lock").open("a") as stream:
            try:
                fcntl.flock(stream, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError as exc:
                raise RuntimeError("A Nexus worker already owns this state") from exc
            yield

    def _event(self, kind, detail, task=None, attempt=None, **data):
        self.db.execute(
            "INSERT INTO events(time,task,attempt,kind,detail,data) VALUES(?,?,?,?,?,?)",
            (time.time(), task, attempt, kind, detail[:24_000], json.dumps(data, ensure_ascii=False)),
        )

    def event(self, *args, **kwargs):
        with self.db:
            self._event(*args, **kwargs)

    def submit(self, title, description, proposed=False, *, after=()):
        title, description = title.strip(), description.strip()
        if not (1 <= len(title) <= 150 and 1 <= len(description) <= 4_000):
            raise ValueError("Task title or description is empty or too long")
        if (len(after) > 8 or any(type(ident) is not int or not 1 <= ident < 2**63 for ident in after)
                or len(set(after)) != len(after)):
            raise ValueError("Specify up to eight distinct positive prerequisite task IDs")
        key = " ".join(title.casefold().split())
        with self.db:
            self.db.execute("BEGIN IMMEDIATE")
            for ident in after:
                row = self.db.execute("SELECT status FROM tasks WHERE id=?", (ident,)).fetchone()
                if row is None or row["status"] == "proposed":
                    raise ValueError(f"Prerequisite #{ident} must be an existing authorized task")
            cursor = self.db.execute(
                "INSERT OR IGNORE INTO tasks(title,title_key,description,status) VALUES(?,?,?,?)",
                (title, key, description, "proposed" if proposed else "queued"),
            )
            if cursor.rowcount:
                self.db.executemany("INSERT INTO task_dependencies VALUES (?, ?)",
                                    ((cursor.lastrowid, ident) for ident in after))
                self._event("proposal" if proposed else "queued", title, cursor.lastrowid,
                            after=list(after))
                return cursor.lastrowid
            return None

    def approve(self, task):
        with self.db:
            cursor = self.db.execute(
                "UPDATE tasks SET status='queued' WHERE id=? AND status='proposed'", (task,)
            )
            if cursor.rowcount != 1:
                raise ValueError("Expected a proposed task")
            self._event("queued", "Operator approved proposal", task)

    def tasks(self):
        query = """
            SELECT tasks.*, (
                SELECT json_group_array(prerequisite) FROM (
                    SELECT prerequisite FROM task_dependencies WHERE task=tasks.id ORDER BY prerequisite
                )
            ) AS after FROM tasks ORDER BY id
        """
        return [dict(row) | {"after": json.loads(row["after"])} for row in self.db.execute(query)]

    def unfinished(self):
        return [dict(row) for row in self.db.execute(
            "SELECT * FROM tasks WHERE status IN ('running','prepared')"
        )]

    def is_prepared(self, task):
        return self.db.execute(
            "SELECT 1 FROM tasks WHERE id=? AND status='prepared'", (task,)
        ).fetchone() is not None

    def prerequisites(self, task):
        return list(self.db.execute(
            """SELECT p.id, p.result FROM task_dependencies d
               JOIN tasks p ON p.id=d.prerequisite WHERE d.task=? ORDER BY p.id""", (task,)
        ))

    def has_queued(self):
        return self.db.execute("SELECT 1 FROM tasks WHERE status='queued' LIMIT 1").fetchone() is not None

    def claim(self, base, maximum, *, task_id=None):
        with self.db:
            self.db.execute("BEGIN IMMEDIATE")
            for row in self.db.execute(
                "SELECT id,attempts FROM tasks WHERE status='queued' AND attempts>=?", (maximum,)
            ).fetchall():
                self.db.execute("UPDATE tasks SET status='failed' WHERE id=?", (row["id"],))
                self._event("failed", "Configured retry limit reached", row["id"], row["attempts"])
            blocked = self.db.execute("""
                WITH RECURSIVE blocked(id) AS (
                    SELECT id FROM tasks WHERE status IN ('failed', 'blocked')
                    UNION
                    SELECT d.task FROM task_dependencies d JOIN blocked b ON d.prerequisite=b.id
                    JOIN tasks child ON child.id=d.task AND child.status='queued'
                )
                SELECT tasks.id, attempts FROM tasks JOIN blocked USING (id)
                WHERE status='queued' ORDER BY tasks.id
            """).fetchall()
            for row in blocked:
                self.db.execute("UPDATE tasks SET status='blocked' WHERE id=?", (row["id"],))
                self._event("blocked", "A prerequisite could not be integrated", row["id"], row["attempts"])
            row = self.db.execute(
                """SELECT id FROM tasks WHERE status='queued' AND ready_at<=?
                   AND (? IS NULL OR id=?)
                   AND NOT EXISTS (
                       SELECT 1 FROM task_dependencies d JOIN tasks p ON p.id=d.prerequisite
                       WHERE d.task=tasks.id AND p.status<>'completed'
                   ) ORDER BY ready_at,id LIMIT 1""",
                (time.time(), task_id, task_id),
            ).fetchone()
            if row is None:
                return None
            self.db.execute(
                "UPDATE tasks SET status='running',attempts=attempts+1,base=?,candidate=NULL WHERE id=?",
                (base, row["id"]),
            )
            task = dict(self.db.execute("SELECT * FROM tasks WHERE id=?", (row["id"],)).fetchone())
            self._event("started", task["title"], task["id"], task["attempts"], base=base)
            return task

    def prepared(self, task, sha):
        with self.db:
            self.db.execute("UPDATE tasks SET status='prepared',candidate=? WHERE id=?", (sha, task["id"]))
            self._event("prepared", sha, task["id"], task["attempts"])

    def finish(self, task, status, detail, *, result=None, delay=0):
        with self.db:
            self.db.execute(
                "UPDATE tasks SET status=?,result=?,ready_at=? WHERE id=?",
                (status, result, time.time() + delay if delay else 0, task["id"]),
            )
            self._event("retry" if status == "queued" else status, detail, task["id"], task["attempts"])

    def history(self, *, task=None, limit=30, kinds=(), exclude_task=None):
        clauses, args = [], []
        if task is not None:
            clauses.append("task=?")
            args.append(task)
        if exclude_task is not None:
            clauses.append("task<>?")
            args.append(exclude_task)
        if kinds:
            clauses.append("kind IN (" + ",".join("?" for _ in kinds) + ")")
            args.extend(kinds)
        where = " WHERE " + " AND ".join(clauses) if clauses else ""
        rows = self.db.execute(
            "SELECT * FROM events" + where + " ORDER BY id DESC LIMIT ?", (*args, limit)
        )
        return [dict(row) | {"data": json.loads(row["data"])} for row in rows]

    def reserve(self, key, interval, *, new_results=False):
        now = time.time()
        with self.db:
            self.db.execute("BEGIN IMMEDIATE")
            row = self.db.execute("SELECT at FROM reservations WHERE key=?", (key,)).fetchone()
            if row is not None and now - row["at"] < interval:
                return False
            if new_results and not self.db.execute(
                "SELECT 1 FROM events WHERE kind IN ('completed','failed') AND time>? LIMIT 1",
                (row["at"] if row is not None else 0,),
            ).fetchone():
                return False
            self.db.execute(
                "INSERT INTO reservations VALUES(?,?) ON CONFLICT(key) DO UPDATE SET at=excluded.at",
                (key, now),
            )
            self._event("reserved", key)
            return True

    def metrics(self, task=None):
        query = """
            SELECT kind, json_extract(data,'$.role') AS role, json_extract(data,'$.model') AS model,
                   count(*) AS count,
                   round(sum(json_extract(data,'$.seconds')), 3) AS seconds,
                   sum(json_extract(data,'$.tokens')) AS reported_tokens,
                   sum(json_extract(data,'$.prompt_tokens')) AS prompt_tokens,
                   sum(json_extract(data,'$.completion_tokens')) AS completion_tokens
            FROM events WHERE (? IS NULL OR task=?)
            GROUP BY kind, role, model ORDER BY kind, role, model
        """
        return [dict(row) for row in self.db.execute(query, (task, task))]
