-- Synthetic Notes staging only: make a second warm migration observable.
UPDATE notes SET body = body || ' [dtms-003]' WHERE id = 1;
