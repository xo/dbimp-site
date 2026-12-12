// Tests of src/lib/expand.mjs. Run with: node --test "src/lib/*.test.mjs"
import assert from "node:assert/strict";
import { test } from "node:test";
import { driverMarkdown, driversMarkdown, expand, importPath } from "./expand.mjs";

test("a dbimp driver and a sister driver have their own import paths", () => {
  assert.equal(
    importPath({ name: "clickhouse", module: "github.com/xo/dbimp" }),
    "github.com/xo/dbimp/clickhouse"
  );
  assert.equal(
    importPath({ name: "oracle", sister: true, module: "github.com/xo/oracle" }),
    "github.com/xo/oracle"
  );
});

test("the start part names the import line and the DSN", () => {
  const text = driverMarkdown("clickhouse", "start", "test");
  assert.match(text, /go get github\.com\/xo\/dbimp\/clickhouse@latest/);
  assert.match(text, /_ "github\.com\/xo\/dbimp\/clickhouse"/);
});

test("the try part uses dbrun with the owner name of dbimp", () => {
  const text = driverMarkdown("rqlite", "try", "test");
  assert.match(text, /DBMETA_OWNER_NAME=dbimp/);
  assert.match(text, /RQLITE_DSN/);
});

test("a hosted database says that dbrun has no server", () => {
  assert.match(driverMarkdown("snowflake", "try", "test"), /dbrun has no server/);
});

test("the sister drivers are in their own group", () => {
  const sisters = driversMarkdown("test", "sister");
  assert.match(sisters, /\/sisters\/oracle\//);
  assert.doesNotMatch(sisters, /\/drivers\//);
});

test("a wrong part fails", () => {
  assert.throws(() => driverMarkdown("rqlite", "nope", "test"), /part must be/);
});

test("expand leaves a page without directives alone", () => {
  assert.equal(expand("# Title\n\ntext\n", "test"), "# Title\n\ntext\n");
});
