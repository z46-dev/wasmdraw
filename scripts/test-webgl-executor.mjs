import fs from "node:fs";
import assert from "node:assert/strict";

const calls = [];
const context = new Proxy({}, {
    get: (_, method) => (...arguments_) => calls.push([method, ...arguments_])
});
const source = fs.readFileSync(new URL("../webgl/executor.js", import.meta.url), "utf8");
const executor = Function("context", source)(context);
const buffer = new ArrayBuffer(512);
const view = new DataView(buffer);
let position = 0;

const u8 = value => view.setUint8(position++, value);
const u32 = value => { view.setUint32(position, value, true); position += 4; };
const i32 = value => { view.setInt32(position, value, true); position += 4; };
const f32 = value => { view.setFloat32(position, value, true); position += 4; };

const resource = {kind: "buffer"};
const location = {kind: "uniform"};
const vertexArray = {kind: "vertex-array"};
executor.registerResource(4, resource);
executor.registerResource(9, location);
executor.registerResource(12, vertexArray);

u8(2); u32(0x8892); u32(4);
u8(12); i32(-2); i32(3); i32(640); i32(480);
u8(26); u32(9); u32(16);
for (let index = 0; index < 16; index++) f32(index + 0.5);
u8(50); u32(3); i32(2); u32(0x1406); u8(1); i32(20); i32(8);
u8(67); u32(9); u32(3); i32(-1); i32(2); i32(-3);
u8(14); u32(4); i32(0); i32(6);
u8(71); u32(12);
u8(72); u32(3); u32(1);
u8(74); u32(4); i32(36); u32(0x1403); u32(0); i32(9);

executor.execute(new Uint8Array(buffer), position);

assert.deepEqual(calls[0], ["bindBuffer", 0x8892, resource]);
assert.deepEqual(calls[1], ["viewport", -2, 3, 640, 480]);
assert.equal(calls[2][0], "uniformMatrix4fv");
assert.equal(calls[2][1], location);
assert.equal(calls[2][2], false);
assert.deepEqual(Array.from(calls[2][3]), Array.from({length: 16}, (_, index) => index + 0.5));
assert.deepEqual(calls[3], ["vertexAttribPointer", 3, 2, 0x1406, true, 20, 8]);
assert.equal(calls[4][0], "uniform1iv");
assert.equal(calls[4][1], location);
assert.deepEqual(Array.from(calls[4][2]), [-1, 2, -3]);
assert.deepEqual(calls[5], ["drawArrays", 4, 0, 6]);
assert.deepEqual(calls[6], ["bindVertexArray", vertexArray]);
assert.deepEqual(calls[7], ["vertexAttribDivisor", 3, 1]);
assert.deepEqual(calls[8], ["drawElementsInstanced", 4, 36, 0x1403, 0, 9]);

console.log("WebGL command executor protocol passed");
