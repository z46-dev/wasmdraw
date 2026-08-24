import assert from "node:assert/strict";
import fs from "node:fs";

const calls = [];
const context = new Proxy({canvas: {width: 640}}, {
    get: (target, property) => property in target
        ? target[property]
        : (...arguments_) => calls.push([property, ...arguments_]),
    set: (target, property, value) => {
        calls.push([property, value]);
        target[property] = value;
        return true;
    }
});
const pathCalls = [];
globalThis.Path2D = class {
    moveTo(...arguments_) { pathCalls.push(["moveTo", ...arguments_]); }
    arc(...arguments_) { pathCalls.push(["arc", ...arguments_]); }
    closePath(...arguments_) { pathCalls.push(["closePath", ...arguments_]); }
};

const source = fs.readFileSync(new URL("../ctx2d/executor.js", import.meta.url), "utf8");
const executor = Function(source)();
const buffer = new ArrayBuffer(1024);
const view = new DataView(buffer);
const bytes = new Uint8Array(buffer);
const encoder = new TextEncoder();
let position = 0;

const u8 = value => view.setUint8(position++, value);
const u32 = value => { view.setUint32(position, value, true); position += 4; };
const f64 = value => { view.setFloat64(position, value, true); position += 8; };
const string = value => {
    const encoded = encoder.encode(value);
    u32(encoded.length);
    bytes.set(encoded, position);
    position += encoded.length;
};

const target = context;
const image = {kind: "image"};
const style = {kind: "gradient"};
const pixels = {kind: "image-data"};
executor.registerTarget(1, target);
executor.registerSource(2, image);
executor.registerStyle(3, style);
executor.registerImageData(4, pixels);

u8(35); u32(1);
u8(21); string("rébeccapurple");
u8(30); string("Hello, 世界"); f64(10); f64(20); u8(1); f64(80);
u8(32); u32(5);
const pathLengthPosition = position; u32(0);
const pathStart = position;
u8(12); f64(1); f64(2);
u8(18); f64(3); f64(4); f64(5); f64(6); f64(7); u8(1);
u8(11);
view.setUint32(pathLengthPosition, position - pathStart, true);
u8(63); u32(5); string("evenodd");
u8(36); u32(2); u8(4); f64(11); f64(12); f64(13); f64(14);
u8(58); u32(2); f64(2.5); f64(4);
u8(64); u32(3);
u8(66); u32(4); u8(4); f64(1); f64(2); f64(3); f64(4); f64(5); f64(6);

executor.execute(bytes, position);

assert.deepEqual(calls[0], ["fillStyle", "rébeccapurple"]);
assert.deepEqual(calls[1], ["fillText", "Hello, 世界", 10, 20, 80]);
assert.deepEqual(pathCalls, [
    ["moveTo", 1, 2],
    ["arc", 3, 4, 5, 6, 7, true],
    ["closePath"]
]);
assert.deepEqual(calls[2], ["fill", executor.getPath(5), "evenodd"]);
assert.deepEqual(calls[3], ["drawImage", image, 11, 12, 13, 14]);
assert.deepEqual(calls[4], ["setLineDash", [2.5, 4]]);
assert.deepEqual(calls[5], ["fillStyle", style]);
assert.deepEqual(calls[6], ["putImageData", pixels, 1, 2, 3, 4, 5, 6]);

assert.throws(() => {
    const invalid = Uint8Array.of(35, 99, 0, 0, 0);
    executor.execute(invalid, invalid.length);
}, /render target is not registered/);

console.log("Canvas 2D command executor protocol passed");
