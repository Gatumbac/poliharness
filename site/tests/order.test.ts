import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import availability from '../src/data/availability.json' with { type: 'json' };
import releases from '../src/data/releases.json' with { type: 'json' };
import { sortByIds } from '../src/lib/order.ts';

const entry = (id: string) => ({ id });

describe('sortByIds', () => {
  it('follows the order of the source ids, not the order received', () => {
    const received = ['c', 'a', 'b'].map(entry);
    assert.deepEqual(sortByIds(received, ['a', 'b', 'c']).map((e) => e.id), ['a', 'b', 'c']);
  });

  it('puts unknown ids last and keeps their relative order', () => {
    const received = ['x', 'b', 'y', 'a'].map(entry);
    assert.deepEqual(sortByIds(received, ['a', 'b']).map((e) => e.id), ['a', 'b', 'x', 'y']);
  });

  it('does not change the input array', () => {
    const received = ['b', 'a'].map(entry);
    sortByIds(received, ['a', 'b']);
    assert.deepEqual(received.map((e) => e.id), ['b', 'a']);
  });

  it('restores the data file order from an alphabetical collection', () => {
    const ids = availability.map((item) => item.id);
    const alphabetical = [...ids].sort().map(entry);
    assert.deepEqual(sortByIds(alphabetical, ids).map((e) => e.id), ids);
    assert.equal(releases.length, 4);
  });
});
