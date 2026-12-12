const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');

const verifier = require('.');
const vectors = require(path.join(__dirname, '..', 'contract_tests', 'vectors.json'));

test('single verification returns boolean and raw code', async () => {
  for (const invalid of vectors.singleInvalidSyntax) {
    const valid = verifier.verifyEmail(invalid);
    assert.equal(typeof valid, 'boolean');
    assert.equal(valid, false);
    assert.equal(verifier.verifyEmailCode(invalid), 0);

    assert.equal(await verifier.verifyEmailAsync(invalid), false);
    assert.equal(await verifier.verifyEmailCodeAsync(invalid), 0);
  }
});

test('empty batch returns empty array (sync and async)', async () => {
  assert.deepEqual(verifier.verifyEmailsBatch([]), []);
  assert.deepEqual(verifier.verifyEmailsBatchDetailed([]), []);
  assert.deepEqual(await verifier.verifyEmailsBatchAsync([]), []);
  assert.deepEqual(await verifier.verifyEmailsBatchDetailedAsync([]), []);
});

test('invalid syntax batch preserves order and schema with and without options', async () => {
  const inputs = vectors.invalidSyntaxBatch;

  for (const opts of [undefined, vectors.batchOptions]) {
    const booleans = verifier.verifyEmailsBatch(inputs, opts);
    assert.deepEqual(booleans, inputs.map(() => false));

    const detailed = verifier.verifyEmailsBatchDetailed(inputs, opts);
    assert.equal(detailed.length, inputs.length);

    detailed.forEach((item, idx) => {
      assert.equal(item.email, inputs[idx]);
      assert.equal(item.isSyntaxValid, false);
      assert.equal(item.domainExists, false);
      assert.equal(item.hasMXRecords, false);
      assert.equal(item.isValid, false);
      assert.equal(item.status, 'invalid_syntax');
    });

    const asyncDetailed = await verifier.verifyEmailsBatchDetailedAsync(inputs, opts);
    assert.deepEqual(asyncDetailed, detailed);

    const summary = verifier.verifyEmailsBatchSummary(inputs, opts);
    assert.deepEqual(summary, {
      total: inputs.length,
      valid: 0,
      invalid: inputs.length,
      inconclusive: 0,
      byStatus: { invalid_syntax: inputs.length },
    });

    const asyncSummary = await verifier.verifyEmailsBatchSummaryAsync(inputs, opts);
    assert.deepEqual(asyncSummary, summary);
  }
});

test('summarizeVerification aggregates all statuses consistently', () => {
  const summary = verifier.summarizeVerification(vectors.summarySample.results);
  assert.deepEqual(summary, vectors.summarySample.expectedSummary);
});

test('async batch calls can run concurrently without blocking', async () => {
  const inputs = vectors.invalidSyntaxBatch;
  const results = await Promise.all([
    verifier.verifyEmailsBatchAsync(inputs, vectors.batchOptions),
    verifier.verifyEmailsBatchDetailedAsync(inputs, vectors.batchOptions),
    verifier.verifyEmailsBatchSummaryAsync(inputs, vectors.batchOptions),
  ]);

  assert.deepEqual(results[0], inputs.map(() => false));
  assert.equal(results[1].length, inputs.length);
  assert.equal(results[2].total, inputs.length);
});

test('invalid options type throws TypeError', async () => {
  assert.throws(() => verifier.verifyEmailsBatch(['bad'], 'not-an-object'), TypeError);
  await assert.rejects(() => verifier.verifyEmailsBatchAsync(['bad'], ['bad']), TypeError);
});
