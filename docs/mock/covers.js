// Draw once per cover at twice the typical card resolution.
const art = new Map();
function paint(canvas, index) {
  const w = 800,
    h = 430;
  canvas.width = w;
  canvas.height = h;
  const c = canvas.getContext("2d");
  if (art.has(index)) {
    c.drawImage(art.get(index), 0, 0);
    return;
  }
  art.set(index, canvas);
  let seed = 789;
  const rnd = () => (seed = (seed * 16807) % 2147483647) / 2147483647;
  function gradient(colors, x = 0, y = 0, X = 0, Y = h) {
    const g = c.createLinearGradient(x, y, X, Y);
    colors.forEach((v, i) => g.addColorStop(i / (colors.length - 1), v));
    return g;
  }
  function base(...colors) {
    c.fillStyle = gradient(colors);
    c.fillRect(0, 0, w, h);
  }
  function sun(x, y, r, color) {
    c.fillStyle = color;
    c.beginPath();
    c.arc(x, y, r, 0, Math.PI * 2);
    c.fill();
  }
  function lines(count, fn) {
    for (let i = 0; i < count; i++) fn(i / count, i);
  }
  const pi = Math.PI;
  switch (index % 9) {
    case 0:
      base("#050821", "#102e9f", "#346bff");
      c.globalCompositeOperation = "lighter";
      lines(240, (t) => {
        c.beginPath();
        c.moveTo(-10, 240 + 180 * t);
        c.bezierCurveTo(
          235,
          560 - 420 * t,
          470,
          -345 + 930 * t,
          820,
          50 + 260 * t,
        );
        c.strokeStyle = gradient(
          ["#0e31945c", "#416aff92", "#acccffad", "#2049ff4f"],
          0,
          0,
          800,
          0,
        );
        c.lineWidth = t < 0.35 ? 1.35 : 0.7;
        c.stroke();
      });
      break;
    case 1:
      base("#ea7658", "#ffb269", "#ffe1a5", "#fd915b");
      sun(522, 178, 110, "#fff3cf");
      [
        "#f78b50",
        "#e66136",
        "#b83929",
        "#75252a",
        "#381825",
        "#191524",
      ].forEach((color, k) => {
        c.fillStyle = color;
        c.beginPath();
        c.moveTo(0, h);
        let n = 0;
        lines(801, (t, x) => {
          n = n * 0.94 + rnd() * 4 - 2;
          c.lineTo(
            x,
            222 +
              k * 37 +
              53 * Math.sin(t * 6 + k * 1.3) +
              15 * Math.sin(t * 15 + k * 3) +
              n,
          );
        });
        c.lineTo(w, h);
        c.fill();
      });
      break;
    case 2:
      base("#d9f5e8", "#9edccf", "#64b9ad");
      c.translate(400, 128);
      for (let i = 3; i >= 0; i--) {
        c.save();
        c.translate(0, i * 57);
        c.transform(1, 0.46, -1, 0.46, 0, 0);
        c.shadowColor = "#003c3977";
        c.shadowBlur = 26;
        c.shadowOffsetY = 26;
        c.beginPath();
        c.roundRect(-125, -125, 250, 250, 19);
        c.fillStyle = gradient(
          ["#095854", "#073937", "#33b59d", "#033633"],
          -125,
          0,
          125,
          0,
        );
        c.fill();
        c.shadowBlur = 0;
        c.shadowOffsetY = 0;
        c.translate(-10, -10);
        c.beginPath();
        c.roundRect(-125, -125, 250, 250, 19);
        c.fillStyle = gradient(
          i
            ? ["#169882", "#72f2c8", "#0e776e"]
            : ["#fcffeb", "#83ffda", "#2fb8a6"],
          -125,
          -100,
          125,
          90,
        );
        c.fill();
        c.strokeStyle = "#eafff8";
        c.lineWidth = 2;
        c.stroke();
        c.clip();
        c.strokeStyle = "#ffffff55";
        c.lineWidth = 1;
        for (let x = -120; x <= 120; x += 20) {
          c.beginPath();
          c.moveTo(x, -125);
          c.lineTo(x, 125);
          c.moveTo(-125, x);
          c.lineTo(125, x);
          c.stroke();
        }
        c.restore();
      }
      break;
    case 3:
      base("#1a0d37", "#4921a1", "#916bf4");
      c.translate(390, 215);
      lines(95, (t) => {
        c.beginPath();
        c.ellipse(0, 0, 290 - 80 * t, 60 + 70 * t, 2.2 + t * 1.88, 0, pi * 2);
        c.lineWidth = 2.3;
        c.strokeStyle = gradient(
          ["#ffcfff", "#a488ff", "#4921a1", "#edbbff"],
          -80,
          -190,
          110,
          160,
        );
        c.stroke();
      });
      break;
    case 4:
      base("#d6dee5", "#faf8f2");
      c.translate(400, 270);
      c.rotate(-0.42);
      lines(28, (t, i) => {
        const x = i * 41 - 580,
          y = -145 + 132 * Math.sin(t * 6.4);
        c.fillStyle = gradient(["#f7f6f1", "#abb2b7"], x, y, x + 32, y);
        c.fillRect(x, y, 32, 630);
        c.fillStyle = "#262a30";
        c.fillRect(x + 32, y, 10, 630);
      });
      break;
    case 5:
      base("#ff785c", "#fa442a");
      c.translate(445, 248);
      c.rotate(-0.6);
      lines(40, (t, i) => {
        c.beginPath();
        c.ellipse(0, 0, 493 - 10 * i, 235 - 5 * i, 0, 0, pi * 2);
        c.strokeStyle = "#280e19";
        c.lineWidth = 1 + 4 * t;
        c.stroke();
        c.translate(-2.3, -1);
      });
      break;
    case 6:
      base("#081726", "#21546c");
      lines(3500, () =>
        sun(rnd() * 800, rnd() * 430, rnd() * 1.4, "#ffffff99"),
      );
      sun(400, 460, 321, "#7be1fd");
      sun(400, 475, 330, gradient(["#45bdef", "#030a18"], 0, 145, 0, 260));
      break;
    case 7:
      base("#ffdc95", "#ffad19");
      c.translate(400, 215);
      lines(40, () => {
        c.rotate(pi / 20);
        c.fillStyle = "#23191a";
        c.fillRect(75, 0, 102, 13);
      });
      break;
    default:
      base("#ffd5e7", "#f6a0bd");
      lines(12, (t, i) =>
        sun(
          155 + i * 46,
          215 + 65 * Math.cos(6 * t),
          113,
          gradient(["#fff3ec", "#fa849d", "#881946"], 0, 130, 0, 340),
        ),
      );
  }
  const pixels = c.getImageData(0, 0, w, h);
  for (let i = 0; i < pixels.data.length; i += 4) {
    const grain = (rnd() - 0.5) * 20;
    for (let j = 0; j < 3; j++) pixels.data[i + j] += grain;
  }
  c.putImageData(pixels, 0, 0);
}
