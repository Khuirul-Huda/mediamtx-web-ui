import { test } from 'node:test';
import assert from 'node:assert/strict';
import { activityQuery, activityStreamUrl, activityDetails, matchesEvent } from '../../js/pages/activity.js';
import { activityLink, monitoringPath } from '../../js/pages/paths/monitoringControl.js';

test('activity query asks for one page of 100 and leaves empty filters out', () => {
  assert.equal(activityQuery({}), '/activity?limit=100');
});

test('activity query carries the path, the event and the paging cursor', () => {
  assert.equal(activityQuery({ path: 'cam/front', event: 'read', before: 42 }),
    '/activity?limit=100&path=cam%2Ffront&event=read&before=42');
});

test('activity stream URL names the path it follows', () => {
  assert.equal(activityStreamUrl('cam/front'), '/api/v1/activity/stream?path=cam%2Ffront');
});

test('activity details render as sorted key=value text', () => {
  assert.equal(activityDetails({ readerId: '7', readerType: 'rtspSession' }), 'readerId=7 readerType=rtspSession');
  assert.equal(activityDetails(undefined), '');
});

test('event filter passes every event when empty and only the chosen kind otherwise', () => {
  assert.equal(matchesEvent({ event: 'online' }, ''), true);
  assert.equal(matchesEvent({ event: 'online' }, 'read'), false);
  assert.equal(matchesEvent({ event: 'read' }, 'read'), true);
});

test('monitoring switch targets the channel by id and links to its activity by path', () => {
  const channel = { id: 3, path: 'cam/front' };

  assert.equal(monitoringPath(channel), '/channels/3/monitoring');
  assert.equal(activityLink(channel), '#/activity?path=cam%2Ffront');
});
