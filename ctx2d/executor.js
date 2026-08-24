const decoder = new TextDecoder();
const paths = new Map();
const sources = new Map();
const targets = new Map();
const styles = new Map();
const imageData = new Map();

function execute(bytes, length) {
    const view = new DataView(bytes.buffer, bytes.byteOffset, length);
    let p = 0;
    let ctx;

    const u8 = () => view.getUint8(p++);

    const u32 = () => {
        const v = view.getUint32(p, true);
        p += 4;
        return v;
    };

    const f64 = () => {
        const v = view.getFloat64(p, true);
        p += 8;
        return v;
    };

    const str = () => {
        const n = u32();
        const v = decoder.decode(bytes.subarray(p, p + n));
        p += n;
        return v;
    };

    const pathCommands = (path, end) => {
        while (p < end) {
            switch (u8()) {
                case 11:
                    path.closePath();
                    break;
                case 12:
                    path.moveTo(f64(), f64());
                    break;
                case 13:
                    path.lineTo(f64(), f64());
                    break;
                case 14:
                    path.bezierCurveTo(f64(), f64(), f64(), f64(), f64(), f64());
                    break;
                case 15:
                    path.quadraticCurveTo(f64(), f64(), f64(), f64());
                    break;
                case 16:
                    path.rect(f64(), f64(), f64(), f64());
                    break;
                case 17:
                    path.roundRect(f64(), f64(), f64(), f64(), f64());
                    break;
                case 18:
                    path.arc(f64(), f64(), f64(), f64(), f64(), !!u8());
                    break;
                case 19:
                    path.arcTo(f64(), f64(), f64(), f64(), f64());
                    break;
                case 20:
                    path.ellipse(f64(), f64(), f64(), f64(), f64(), f64(), f64(), !!u8());
                    break;
                default:
                    throw new Error("wasmdraw: invalid Path2D command");
            }
        }
    };

    while (p < length) {
        switch (u8()) {
            case 1:
                ctx.clearRect(f64(), f64(), f64(), f64());
                break;
            case 2:
                ctx.save();
                break;
            case 3:
                ctx.restore();
                break;
            case 4:
                ctx.translate(f64(), f64());
                break;
            case 5:
                ctx.scale(f64(), f64());
                break;
            case 6:
                ctx.rotate(f64());
                break;
            case 7:
                ctx.transform(f64(), f64(), f64(), f64(), f64(), f64());
                break;
            case 8:
                ctx.setTransform(f64(), f64(), f64(), f64(), f64(), f64());
                break;
            case 9:
                ctx.resetTransform();
                break;
            case 10:
                ctx.beginPath();
                break;
            case 11:
                ctx.closePath();
                break;
            case 12:
                ctx.moveTo(f64(), f64());
                break;
            case 13:
                ctx.lineTo(f64(), f64());
                break;
            case 14:
                ctx.bezierCurveTo(f64(), f64(), f64(), f64(), f64(), f64());
                break;
            case 15:
                ctx.quadraticCurveTo(f64(), f64(), f64(), f64());
                break;
            case 16:
                ctx.rect(f64(), f64(), f64(), f64());
                break;
            case 17:
                ctx.roundRect(f64(), f64(), f64(), f64(), f64());
                break;
            case 18:
                ctx.arc(f64(), f64(), f64(), f64(), f64(), !!u8());
                break;
            case 19:
                ctx.arcTo(f64(), f64(), f64(), f64(), f64());
                break;
            case 20:
                ctx.ellipse(f64(), f64(), f64(), f64(), f64(), f64(), f64(), !!u8());
                break;
            case 21:
                ctx.fillStyle = str();
                break;
            case 22:
                ctx.strokeStyle = str();
                break;
            case 23:
                ctx.lineWidth = f64();
                break;
            case 24:
                ctx.globalAlpha = f64();
                break;
            case 25:
                ctx.font = str();
                break;
            case 26:
                ctx.fill();
                break;
            case 27:
                ctx.stroke();
                break;
            case 28:
                ctx.fillRect(f64(), f64(), f64(), f64());
                break;
            case 29:
                ctx.strokeRect(f64(), f64(), f64(), f64());
                break;
            case 30: {
                const s = str();
                const x = f64();
                const y = f64();
                u8() ? ctx.fillText(s, x, y, f64()) : ctx.fillText(s, x, y);
            } break;
            case 31: {
                const s = str();
                const x = f64();
                const y = f64();
                u8() ? ctx.strokeText(s, x, y, f64()) : ctx.strokeText(s, x, y);
            } break;
            case 32: {
                const id = u32();
                const n = u32();
                const end = p + n;
                const path = new Path2D();
                pathCommands(path, end);
                paths.set(id, path);
            } break;
            case 33:
                ctx.fill(paths.get(u32()));
                break;
            case 34:
                ctx.stroke(paths.get(u32()));
                break;
            case 35:
                ctx = targets.get(u32());
                if (!ctx) {
                    throw new Error("wasmdraw: render target is not registered");
                }

                break;
            case 36: {
                const source = sources.get(u32());
                const count = u8();
                if (!source) {
                    throw new Error("wasmdraw: image source is not registered");
                }

                switch (count) {
                    case 2:
                        ctx.drawImage(source, f64(), f64());
                        break;
                    case 4:
                        ctx.drawImage(source, f64(), f64(), f64(), f64());
                        break;
                    case 8:
                        ctx.drawImage(source, f64(), f64(), f64(), f64(), f64(), f64(), f64(), f64());
                        break;
                    default:
                        throw new Error("wasmdraw: invalid drawImage argument count");
                }
            } break;
            case 37: ctx.direction = str(); break;
            case 38: ctx.filter = str(); break;
            case 39: ctx.fontKerning = str(); break;
            case 40: ctx.fontStretch = str(); break;
            case 41: ctx.fontVariantCaps = str(); break;
            case 42: ctx.globalCompositeOperation = str(); break;
            case 43: ctx.imageSmoothingEnabled = !!u8(); break;
            case 44: ctx.imageSmoothingQuality = str(); break;
            case 45: ctx.letterSpacing = str(); break;
            case 46: ctx.lineCap = str(); break;
            case 47: ctx.lineDashOffset = f64(); break;
            case 48: ctx.lineJoin = str(); break;
            case 49: ctx.miterLimit = f64(); break;
            case 50: ctx.shadowBlur = f64(); break;
            case 51: ctx.shadowColor = str(); break;
            case 52: ctx.shadowOffsetX = f64(); break;
            case 53: ctx.shadowOffsetY = f64(); break;
            case 54: ctx.textAlign = str(); break;
            case 55: ctx.textBaseline = str(); break;
            case 56: ctx.textRendering = str(); break;
            case 57: ctx.wordSpacing = str(); break;
            case 58: {
                const count = u32();
                const segments = new Array(count);
                for (let i = 0; i < count; i++) segments[i] = f64();
                ctx.setLineDash(segments);
            } break;
            case 59: ctx.clip(str()); break;
            case 60: ctx.clip(paths.get(u32()), str()); break;
            case 61:
                if (typeof ctx.reset === "function") ctx.reset();
                else ctx.canvas.width = ctx.canvas.width;
                break;
            case 62: ctx.fill(str()); break;
            case 63: ctx.fill(paths.get(u32()), str()); break;
            case 64: ctx.fillStyle = styles.get(u32()); break;
            case 65: ctx.strokeStyle = styles.get(u32()); break;
            case 66: {
                const pixels = imageData.get(u32());
                const count = u8();
                const dx = f64(), dy = f64();
                if (count === 0) ctx.putImageData(pixels, dx, dy);
                else if (count === 4) ctx.putImageData(pixels, dx, dy, f64(), f64(), f64(), f64());
                else throw new Error("wasmdraw: invalid putImageData argument count");
            } break;
            default:
                throw new Error("wasmdraw: invalid canvas command");
        }
    }
}

return {
    execute,
    registerSource(id, source) { sources.set(id, source); },
    deleteSource(id) { sources.delete(id); },
    registerTarget(id, context) { targets.set(id, context); },
    deleteTarget(id) { targets.delete(id); },
    getPath(id) { return paths.get(id); },
    registerStyle(id, style) { styles.set(id, style); },
    registerImageData(id, pixels) { imageData.set(id, pixels); },
    deleteImageData(id) { imageData.delete(id); }
};
