import { test } from 'node:test';
import assert from 'node:assert/strict';
import { LatestOnly } from '../../js/core/latestOnly.js';

/** A task whose result the test settles by hand, remembering the signal it was given. */
function controlledTask() {
    const task = (signal) => {
        task.signal = signal;
        return new Promise((resolve, reject) => {
            task.resolve = resolve;
            task.reject = reject;
        });
    };
    return task;
}

const STALE = { stale: true };

test('run resolves with the value of a run that nothing replaced', async () => {
    const latest = new LatestOnly();
    const task = controlledTask();

    const outcome = latest.run(task);
    task.resolve('clips');

    assert.deepEqual(await outcome, { stale: false, value: 'clips' });
});

test('run reports a replaced run as stale even though it finishes with a value later', async () => {
    const latest = new LatestOnly();
    const older = controlledTask();
    const newer = controlledTask();

    const olderOutcome = latest.run(older);
    const newerOutcome = latest.run(newer);
    newer.resolve('new clips');
    older.resolve('old clips');

    assert.deepEqual(await newerOutcome, { stale: false, value: 'new clips' });
    assert.deepEqual(await olderOutcome, STALE);
});

test('run reports a replaced run as stale when it finishes first and the newer run is still going', async () => {
    const latest = new LatestOnly();
    const older = controlledTask();
    const newer = controlledTask();

    const olderOutcome = latest.run(older);
    latest.run(newer);
    older.resolve('old clips');

    assert.deepEqual(await olderOutcome, STALE);
});

test('run reports a replaced run as stale when it fails, so its error is not shown', async () => {
    const latest = new LatestOnly();
    const older = controlledTask();
    const newer = controlledTask();

    const olderOutcome = latest.run(older);
    latest.run(newer);
    older.reject(new Error('connection lost'));

    assert.deepEqual(await olderOutcome, STALE);
});

test('run aborts the signal of the run it replaces, and only that one', async () => {
    const latest = new LatestOnly();
    const older = controlledTask();
    const newer = controlledTask();

    latest.run(older);
    latest.run(newer);

    assert.equal(older.signal.aborted, true);
    assert.equal(newer.signal.aborted, false);
});

test('run lets only the last of three runs count', async () => {
    const latest = new LatestOnly();
    const [first, second, third] = [controlledTask(), controlledTask(), controlledTask()];

    const outcomes = [latest.run(first), latest.run(second), latest.run(third)];
    third.resolve('c');
    second.resolve('b');
    first.resolve('a');

    assert.deepEqual(await Promise.all(outcomes), [STALE, STALE, { stale: false, value: 'c' }]);
});

test('run rejects with the error of a failing run that is still the newest', async () => {
    const latest = new LatestOnly();
    const task = controlledTask();
    const failure = new Error('server down');

    const outcome = latest.run(task);
    task.reject(failure);

    await assert.rejects(outcome, failure);
});

test('run does not treat a run that finished as replaced by the next one', async () => {
    const latest = new LatestOnly();
    const first = controlledTask();
    const second = controlledTask();

    const firstOutcome = latest.run(first);
    first.resolve('a');
    const finished = await firstOutcome;
    latest.run(second);

    assert.deepEqual(finished, { stale: false, value: 'a' });
    assert.equal(first.signal.aborted, false);
});

test('cancel makes the run in flight stale and aborts its signal', async () => {
    const latest = new LatestOnly();
    const task = controlledTask();

    const outcome = latest.run(task);
    latest.cancel();
    task.resolve('clips');

    assert.equal(task.signal.aborted, true);
    assert.deepEqual(await outcome, STALE);
});

test('cancel with nothing running does nothing', () => {
    assert.doesNotThrow(() => new LatestOnly().cancel());
});

test('cancel after a run finished leaves that run\'s result alone', async () => {
    const latest = new LatestOnly();
    const task = controlledTask();

    const outcome = latest.run(task);
    task.resolve('clips');
    const finished = await outcome;
    latest.cancel();

    assert.deepEqual(finished, { stale: false, value: 'clips' });
    assert.equal(task.signal.aborted, false);
});

test('run still works after a cancel', async () => {
    const latest = new LatestOnly();
    latest.cancel();
    const task = controlledTask();

    const outcome = latest.run(task);
    task.resolve('clips');

    assert.deepEqual(await outcome, { stale: false, value: 'clips' });
});

test('cancel still stops the newest run after an older run has finished', async () => {
    const latest = new LatestOnly();
    const older = controlledTask();
    const newer = controlledTask();

    const olderOutcome = latest.run(older);
    latest.run(newer);
    older.resolve('old clips');
    await olderOutcome;
    latest.cancel();

    assert.equal(newer.signal.aborted, true);
});
