const resources = new Map();

function execute(bytes, length) {
    const view = new DataView(bytes.buffer, bytes.byteOffset, length);
    let position = 0;
    const u8 = () => view.getUint8(position++);
    const u32 = () => { const value = view.getUint32(position, true); position += 4; return value; };
    const i32 = () => { const value = view.getInt32(position, true); position += 4; return value; };
    const f32 = () => { const value = view.getFloat32(position, true); position += 4; return value; };
    const resource = () => resources.get(u32()) ?? null;
    const matrix = () => {
        const count = u32();
        const value = new Float32Array(count);
        for (let index = 0; index < count; index++) value[index] = f32();
        return value;
    };
    const integers = () => {
        const count = u32();
        const value = new Int32Array(count);
        for (let index = 0; index < count; index++) value[index] = i32();
        return value;
    };

    while (position < length) {
        switch (u8()) {
            case 1: context.activeTexture(u32()); break;
            case 2: context.bindBuffer(u32(), resource()); break;
            case 3: context.bindTexture(u32(), resource()); break;
            case 4: context.useProgram(resource()); break;
            case 5: context.clear(u32()); break;
            case 6: context.clearColor(f32(), f32(), f32(), f32()); break;
            case 7: context.clearDepth(f32()); break;
            case 8: context.clearStencil(i32()); break;
            case 9: context.colorMask(!!u8(), !!u8(), !!u8(), !!u8()); break;
            case 10: context.enable(u32()); break;
            case 11: context.disable(u32()); break;
            case 12: context.viewport(i32(), i32(), i32(), i32()); break;
            case 13: context.scissor(i32(), i32(), i32(), i32()); break;
            case 14: context.drawArrays(u32(), i32(), i32()); break;
            case 15: context.drawElements(u32(), i32(), u32(), u32()); break;
            case 16: context.uniform1f(resource(), f32()); break;
            case 17: context.uniform2f(resource(), f32(), f32()); break;
            case 18: context.uniform3f(resource(), f32(), f32(), f32()); break;
            case 19: context.uniform4f(resource(), f32(), f32(), f32(), f32()); break;
            case 20: context.uniform1i(resource(), i32()); break;
            case 21: context.uniform2i(resource(), i32(), i32()); break;
            case 22: context.uniform3i(resource(), i32(), i32(), i32()); break;
            case 23: context.uniform4i(resource(), i32(), i32(), i32(), i32()); break;
            case 24: context.uniformMatrix2fv(resource(), false, matrix()); break;
            case 25: context.uniformMatrix3fv(resource(), false, matrix()); break;
            case 26: context.uniformMatrix4fv(resource(), false, matrix()); break;
            case 27: context.blendColor(f32(), f32(), f32(), f32()); break;
            case 28: context.blendEquation(u32()); break;
            case 29: context.blendEquationSeparate(u32(), u32()); break;
            case 30: context.blendFunc(u32(), u32()); break;
            case 31: context.blendFuncSeparate(u32(), u32(), u32(), u32()); break;
            case 32: context.cullFace(u32()); break;
            case 33: context.depthFunc(u32()); break;
            case 34: context.depthMask(!!u8()); break;
            case 35: context.depthRange(f32(), f32()); break;
            case 36: context.frontFace(u32()); break;
            case 37: context.hint(u32(), u32()); break;
            case 38: context.lineWidth(f32()); break;
            case 39: context.pixelStorei(u32(), i32()); break;
            case 40: context.polygonOffset(f32(), f32()); break;
            case 41: context.sampleCoverage(f32(), !!u8()); break;
            case 42: context.stencilFunc(u32(), i32(), u32()); break;
            case 43: context.stencilFuncSeparate(u32(), u32(), i32(), u32()); break;
            case 44: context.stencilMask(u32()); break;
            case 45: context.stencilMaskSeparate(u32(), u32()); break;
            case 46: context.stencilOp(u32(), u32(), u32()); break;
            case 47: context.stencilOpSeparate(u32(), u32(), u32(), u32()); break;
            case 48: context.enableVertexAttribArray(u32()); break;
            case 49: context.disableVertexAttribArray(u32()); break;
            case 50: context.vertexAttribPointer(u32(), i32(), u32(), !!u8(), i32(), i32()); break;
            case 51: context.vertexAttrib1f(u32(), f32()); break;
            case 52: context.vertexAttrib2f(u32(), f32(), f32()); break;
            case 53: context.vertexAttrib3f(u32(), f32(), f32(), f32()); break;
            case 54: context.vertexAttrib4f(u32(), f32(), f32(), f32(), f32()); break;
            case 55: context.texParameteri(u32(), u32(), i32()); break;
            case 56: context.texParameterf(u32(), u32(), f32()); break;
            case 57: context.generateMipmap(u32()); break;
            case 58: context.bindFramebuffer(u32(), resource()); break;
            case 59: context.bindRenderbuffer(u32(), resource()); break;
            case 60: context.framebufferRenderbuffer(u32(), u32(), u32(), resource()); break;
            case 61: context.framebufferTexture2D(u32(), u32(), u32(), resource(), i32()); break;
            case 62: context.renderbufferStorage(u32(), u32(), i32(), i32()); break;
            case 63: context.uniform1fv(resource(), matrix()); break;
            case 64: context.uniform2fv(resource(), matrix()); break;
            case 65: context.uniform3fv(resource(), matrix()); break;
            case 66: context.uniform4fv(resource(), matrix()); break;
            case 67: context.uniform1iv(resource(), integers()); break;
            case 68: context.uniform2iv(resource(), integers()); break;
            case 69: context.uniform3iv(resource(), integers()); break;
            case 70: context.uniform4iv(resource(), integers()); break;
            case 71: context.bindVertexArray(resource()); break;
            case 72: context.vertexAttribDivisor(u32(), u32()); break;
            case 73: context.drawArraysInstanced(u32(), i32(), i32(), i32()); break;
            case 74: context.drawElementsInstanced(u32(), i32(), u32(), u32(), i32()); break;
            default: throw new Error("wasmdraw: invalid WebGL command");
        }
    }
}

return {
    execute,
    registerResource(id, value) { resources.set(id, value); },
    deleteResource(id) { resources.delete(id); }
};
