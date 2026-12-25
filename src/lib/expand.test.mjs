// Tests of src/lib/expand.mjs. Run with: node --test "src/lib/*.test.mjs"
import assert from "node:assert/strict";
import { test } from "node:test";
import {
  driverMarkdown,
  driversMarkdown,
  expand,
  importPath,
  oldestText,
  portText,
} from "./expand.mjs";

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

test("the port comes from the table of the README, and then from the form", () => {
  assert.equal(
    portText({ port: 8123, defaultPort: "8123, or 8443 with TLS" }),
    "If the DSN names no port, the driver uses 8123, or 8443 with TLS."
  );
  assert.equal(portText({ defaultPort: "None. The DSN takes no port" }), "The DSN takes no port.");
  assert.equal(portText({ port: 8123 }), "The form names the port 8123.");
  assert.equal(portText({}), "");
});

test("a driver names the oldest release tested, and a hosted service has none", () => {
  assert.equal(oldestText({ oldestTested: "X 1.2." }), "Oldest release tested: X 1.2.");
  assert.equal(oldestText({ oldestTested: "none. The service is hosted." }), "");
  assert.equal(oldestText({}), "");
});

test("an option says when the driver refuses it, and a name in angle brackets stays", () => {
  assert.match(
    driverMarkdown("databend", "reference", "test"),
    /WithReadonly[^\n]*fails with dbimp\.ErrNotSupported/
  );
  assert.match(driverMarkdown("trino", "reference", "test"), /session\.\\<name>/);
});

test("a wrong part fails", () => {
  assert.throws(() => driverMarkdown("rqlite", "nope", "test"), /part must be/);
});

test("expand leaves a page without directives alone", () => {
  assert.equal(expand("# Title\n\ntext\n", "test"), "# Title\n\ntext\n");
});
