/* RealmBudget launch film.
 *
 * Every pixel is a function of t. `seek(t)` computes the whole frame:
 * no transitions, no timers, no state carried between frames.
 *
 * 120 BPM, 14 bars, 28.0 s. Beat = 0.5 s, bar = 2.0 s.
 */
(function () {
    "use strict";

    var BEAT = 0.5;
    var BAR = 2.0;
    var DUR = 28.0;

    var $ = function (id) { return document.getElementById(id); };

    /* ------------------------------------------------------------ springs */

    function clamp(x, a, b) {
        a = a === undefined ? 0 : a;
        b = b === undefined ? 1 : b;
        return x < a ? a : (x > b ? b : x);
    }

    function stepR(tau, w, z) {
        if (tau <= 0) return 0;
        if (z >= 1) {
            var x = w * tau;
            return 1 - Math.exp(-x) * (1 + x);
        }
        var wd = w * Math.sqrt(1 - z * z);
        return 1 - Math.exp(-z * w * tau) * (Math.cos(wd * tau) + (z * w / wd) * Math.sin(wd * tau));
    }

    function Track(v0) {
        this.v0 = v0;
        this.cur = v0;
        this.ev = [];
    }

    Track.prototype.to = function (t, v, w, z) {
        w = w === undefined ? 20 : w;
        z = z === undefined ? 0.9 : z;
        if (v !== this.cur) {
            this.ev.push([t, v - this.cur, w, z]);
            this.cur = v;
        }
        return this;
    };

    Track.prototype.at = function (t) {
        var v = this.v0;
        for (var i = 0; i < this.ev.length; i++) {
            var e = this.ev[i];
            if (t > e[0]) v += e[1] * stepR(t - e[0], e[2], e[3]);
        }
        return v;
    };

    function easeOut(t) {
        t = clamp(t);
        return 1 - Math.pow(1 - t, 3);
    }

    function countUp(t, t0, dur, to) {
        return Math.round(to * easeOut((t - t0) / dur));
    }

    function fmt(n) {
        return Math.round(n).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ",");
    }

    function slice(str, p) {
        return str.slice(0, Math.max(0, Math.min(str.length, Math.round(str.length * clamp(p)))));
    }

    /* ------------------------------------------------------------ content */

    var GAS = {
        publish: 4442361,
        register: 2815835,
        postquest: 3046517,
        publishTx: 4363399,
        saved: 1908891
    };

    var HASH = "sha256:0943cbd3…";

    /* ------------------------------------------------------------ elements */

    var el = {
        world: $("world"),
        checkTail: null,
        card: $("card"),
        hair: $("hair"),
        word: $("l-word"),
        realm: $("l-realm"),
        check: $("l-check"),
        report: $("l-report"),
        lint: $("l-lint"),
        board: $("l-board"),
        outro: $("l-outro"),
        human: $("human"),
        agent: $("agent"),
        ripple: $("ripple"),
        debug: $("debug")
    };

    var text = {
        type: $("w-type"),
        caret: $("w-caret"),
        realmGas: [$("r-gas-1"), $("r-gas-2"), $("r-gas-3")],
        realmStat: [$("r-st-1"), $("r-st-2"), $("r-st-3")],
        realmRow: el.realm ? el.realm.querySelectorAll(".row") : [],
        cmd: $("c-cmd"),
        meter: $("c-meter"),
        checkLines: [$("c-l1"), $("c-l2"), $("c-l3"), $("c-l4"), $("c-l5"), $("c-l6")],
        checkGas: [$("c-gas-1"), $("c-gas-2"), $("c-gas-3")],
        big: $("p-big"),
        factBudget: $("p-fact-budget"),
        state: $("p-state"),
        fill: $("p-fill"),
        over: $("p-over"),
        handle: $("p-handle"),
        handleLabel: $("p-handle-label"),
        scaleBudget: $("p-scale-budget"),
        hash: $("p-hash"),
        note: $("p-note"),
        lintCode: $("l-code"),
        lintFile: $("l-file"),
        lintFlag: $("l-flag"),
        lintFixed: $("l-fixed"),
        lintSave: $("l-save"),
        boardRealm: $("b-realm"),
        boardHash: $("b-hash"),
        boardGas: $("b-gas"),
        boardHeight: $("b-height")
    };

    /* ------------------------------------------------------------ tracks */

    var T = {};

    (function build() {
        /* card geometry, issued 0.22 s early so it lands on the bar line */
        T.w = new Track(700).to(3.62, 940, 22, 0.92).to(19.62, 980, 22, 0.92).to(23.9, 700, 22, 0.92);
        T.h = new Track(300).to(3.62, 600, 22, 0.92).to(19.62, 320, 22, 0.92).to(23.9, 300, 22, 0.92);
        T.r = new Track(30).to(3.62, 26, 22, 0.92).to(19.62, 20, 22, 0.92).to(23.9, 30, 22, 0.92);
        T.sc = new Track(0.93).to(0.02, 1, 13, 0.88);

        /* log2 zoom */
        T.z = new Track(Math.log2(0.95))
            .to(0.9, Math.log2(1.28), 16, 0.95)
            .to(3.62, Math.log2(1.36), 18, 0.95)
            .to(7.62, Math.log2(1.40), 16, 0.95)
            .to(11.62, Math.log2(1.30), 16, 0.95)
            .to(15.62, Math.log2(1.38), 16, 0.95)
            .to(19.62, Math.log2(1.30), 16, 0.95)
            .to(23.9, Math.log2(1.28), 18, 0.95);

        /* agent cursor */
        T.ax = new Track(150);
        T.ay = new Track(260);
        T.ax.to(4.20, 420, 18, 0.9).to(5.55, -300, 18, 0.88).to(6.40, 330, 16, 0.9)
            .to(7.70, 390, 18, 0.9)
            .to(8.10, -280, 18, 0.9).to(8.95, -300, 16, 0.9)
            .to(10.85, 330, 18, 0.9)
            .to(12.40, 320, 18, 0.9).to(13.15, 235, 18, 0.9).to(14.40, 281, 26, 0.95)
            .to(14.90, 360, 18, 0.9)
            .to(16.30, 360, 18, 0.9).to(17.05, -240, 18, 0.9).to(17.95, 350, 18, 0.9)
            .to(20.30, 380, 18, 0.9).to(21.20, 300, 18, 0.9).to(22.30, 430, 18, 0.9)
            .to(24.20, 700, 16, 0.95);
        T.ay.to(4.20, 320, 18, 0.9).to(5.55, 96, 18, 0.88).to(6.40, 230, 16, 0.9)
            .to(7.70, 96, 18, 0.9)
            .to(8.10, -40, 18, 0.9).to(8.95, -186, 16, 0.9)
            .to(10.85, 170, 18, 0.9)
            .to(12.40, -40, 18, 0.9).to(13.15, 0, 18, 0.9).to(14.40, 0, 26, 0.95)
            .to(14.90, 150, 18, 0.9)
            .to(16.30, -110, 18, 0.9).to(17.05, -212, 18, 0.9).to(17.95, 120, 18, 0.9)
            .to(20.30, 150, 18, 0.9).to(21.20, 40, 18, 0.9).to(22.30, 190, 18, 0.9)
            .to(24.20, 470, 16, 0.95);

        /* human cursor in the intro */
        T.hx = new Track(300).to(1.30, 150, 20, 0.9).to(2.55, 70, 22, 0.9).to(3.50, 240, 18, 0.9);
        T.hy = new Track(330).to(1.30, 235, 20, 0.9).to(2.55, 118, 22, 0.9).to(3.50, 320, 18, 0.9);
    })();

    /* accent per scene, mixed in steps */
    var ACCENTS = [
        [0.0, [34, 211, 238]],
        [7.9, [232, 121, 249]],
        [15.9, [34, 211, 238]],
        [19.9, [251, 191, 36]],
        [23.9, [124, 58, 237]]
    ];

    function accent(t) {
        var a = ACCENTS[0][1];
        for (var i = 0; i < ACCENTS.length; i++) {
            if (t >= ACCENTS[i][0]) a = ACCENTS[i][1];
        }
        return "rgb(" + a[0] + "," + a[1] + "," + a[2] + ")";
    }

    /* ------------------------------------------------------------ helpers */

    var last = {};

    function setText(node, value) {
        if (!node) return;
        if (last[node.id] === value) return;
        node.textContent = value;
        last[node.id] = value;
    }

    function style(node, prop, value) {
        if (!node) return;
        node.style[prop] = value;
    }

    function vis(t, tin, tout, dOut) {
        dOut = dOut === undefined ? 0.14 : dOut;
        var e = stepR(t - tin, 26, 1);
        var x = tout === null || tout === undefined ? 0 : clamp((t - tout) / dOut);
        var xo = x * x;
        return {
            o: e * (1 - xo),
            b: (1 - e) * 10 + xo * 10,
            dy: (1 - e) * 18 - xo * 10,
            e: e
        };
    }

    function paint(node, v) {
        if (!node) return;
        node.style.opacity = v.o.toFixed(4);
        node.style.filter = v.b > 0.2 ? "blur(" + v.b.toFixed(2) + "px)" : "none";
        node.style.transform = "translateY(" + v.dy.toFixed(2) + "px)";
    }

    function flash(node, t, at, len, alpha) {
        var d = t - at;
        if (d < 0 || d > len) return 0;
        return Math.sin((d / len) * Math.PI) * alpha;
    }

    /* ------------------------------------------------------------ cursor */

    function cursor(node, x, y, opts, t, clickTimes, seed) {
        var live = stepR(t - opts.born, 16, 0.8);
        var gone = opts.die === null ? 0 : clamp((t - opts.die) / 0.25);
        var op = live * (1 - gone);
        var press = 0;
        for (var i = 0; i < clickTimes.length; i++) {
            var d = (t - clickTimes[i]) / 0.055;
            press += Math.exp(-d * d);
        }
        var s = (1 - 0.16 * Math.min(1, press)) * (0.6 + 0.4 * live);
        node.style.opacity = op.toFixed(4);
        node.style.transform = "translate(" + x.toFixed(2) + "px," + y.toFixed(2) + "px) scale(" + s.toFixed(3) + ")";
        node.style.display = op < 0.002 ? "none" : "block";
        if (node === el.agent && op > 0.001) {
            node.style.zIndex = 6;
        }
    }

    function ripple(t, x, y, at, color) {
        var d = t - at;
        if (d < 0 || d > 0.45) { el.ripple.style.opacity = "0"; return; }
        var p = d / 0.45;
        var r = 0.35 + p * 1.5;
        el.ripple.style.opacity = ((1 - p) * 0.55).toFixed(3);
        el.ripple.style.transform = "translate(" + (x - 32).toFixed(2) + "px," + (y - 32).toFixed(2) + "px) scale(" + r.toFixed(3) + ")";
        el.ripple.style.borderColor = color || "#22d3ee";
    }

    /* ------------------------------------------------------------ scenes */

    var CLICKS_AGENT = [5.90, 7.86, 13.18, 14.42, 17.08, 21.20];
    var CLICKS_HUMAN = [2.62];

    function sceneWord(t) {
        paint(el.word, vis(t, 0.05, 3.8, 0.16));
        var brand = el.word.querySelector(".brand");
        var tag = el.word.querySelector(".tag");
        var line = el.word.querySelector(".typed");
        var live = el.word.querySelector(".live");

        paint(brand, vis(t, 0.12, 3.8));
        paint(tag, vis(t, 0.55, 3.8));
        paint(line, vis(t, 0.9, 3.8));
        paint(live, vis(t, 1.6, 3.8));

        var typed = "know it before it ships.";
        setText(text.type, slice(typed, (t - 1.0) / 1.5));
        var typing = t > 0.9 && t < 2.7;
        var on = typing ? 1 : (Math.floor((t - 0.9) / 0.5) % 2 === 0 ? 1 : 0);
        style(text.caret, "opacity", String(on));
    }

    function sceneRealm(t) {
        paint(el.realm, vis(t, 3.84, 7.8, 0.16));

        var head = el.realm.querySelector(".head");
        var foot = el.realm.querySelector(".foot");
        paint(head, vis(t, 3.9, 7.8));
        paint(foot, vis(t, 4.9, 7.8));

        for (var i = 0; i < text.realmRow.length; i++) {
            var tin = 4.25 + i * 0.5;
            paint(text.realmRow[i], vis(t, Math.max(tin, 3.95), 7.8));
        }

        setText(text.realmGas[0], fmt(countUp(t, 4.35, 0.75, GAS.publish)));
        setText(text.realmGas[1], fmt(countUp(t, 4.85, 0.75, GAS.register)));
        setText(text.realmGas[2], fmt(countUp(t, 5.35, 0.75, GAS.postquest)));

        /* gas unit spans */
        for (var k = 0; k < text.realmGas.length; k++) {
            if (!text.realmGas[k]) continue;
            var unit = text.realmGas[k].querySelector("span");
            if (unit) unit.style.opacity = t > 4.35 + k * 0.5 ? "1" : "0";
        }

        var pressed = t >= 5.95;
        for (var s = 0; s < text.realmStat.length; s++) {
            if (!text.realmStat[s]) continue;
            text.realmStat[s].style.opacity = t > 4.9 + s * 0.15 ? "1" : "0";
            text.realmStat[s].style.color = (s === 2 && pressed) ? "#22d3ee" : "#34d399";
        }
    }

    function sceneCheck(t) {
        paint(el.check, vis(t, 7.84, 11.8, 0.16));

        var bar = el.check.querySelector(".bar");
        paint(bar, vis(t, 7.9, 11.8));

        setText(text.cmd, slice("realmbudget check live.toml", (t - 8.2) / 0.75));
        if (text.cmd) {
            text.cmd.style.opacity = t > 8.2 ? "1" : "0";
        }

        var meterP = easeOut((t - 8.95) / 0.8);
        style(text.meter, "width", (meterP * 100).toFixed(2) + "%");
        if (text.meter) text.meter.style.opacity = t > 8.9 ? "1" : "0";

        setText(text.checkLines[0], t > 8.95 ? "> measuring 3 calls on testnet" : "");
        paint(text.checkLines[0], vis(t, 8.9, 12.0, 0.12));

        var rows = [
            ["Publish", GAS.publish, 9.5],
            ["Register", GAS.register, 10.0],
            ["PostQuest", GAS.postquest, 10.5]
        ];
        for (var i = 0; i < rows.length; i++) {
            var node = text.checkLines[1 + i];
            if (!node) continue;
            paint(node, vis(t, rows[i][2], 12.0, 0.12));
            var g = countUp(t, rows[i][2] + 0.05, 0.5, rows[i][1]);
            var html = rows[i][0] + "      " + fmt(g) + " gas";
            if (last["row" + i] !== html) {
                node.textContent = html;
                last["row" + i] = html;
            }
            node.style.color = (i === 2 && t > 11.0) ? "#fbbf24" : "";
        }

        if (!el.checkTail) el.checkTail = el.check.querySelector(".tail");
        paint(el.checkTail, vis(t, 10.95, 12.0, 0.12));
        setText(text.checkLines[5], t > 11.3 ? "exit 1 · 1 call over · +1.6%" : "");
        if (text.checkLines[5]) text.checkLines[5].style.color = "#fbbf24";

        var over = t >= 11.0;
        var pulse = over ? 0.35 + 0.25 * Math.sin((t - 11.0) * 9) : 0;
        style(el.card, "borderColor", over ? "rgba(251,191,36," + (0.25 + pulse * 0.4).toFixed(2) + ")" : "");
    }

    function sceneReport(t) {
        paint(el.report, vis(t, 11.84, 15.8, 0.16));

        var top = el.report.querySelector(".top");
        var track = el.report.querySelector(".track");
        var scale = el.report.querySelector(".scale");
        paint(top, vis(t, 11.95, 15.8));
        paint(track, vis(t, 12.15, 15.8));
        paint(scale, vis(t, 12.3, 15.8));

        /* the drag: while held the budget follows the cursor exactly */
        var held = t >= 13.15 && t <= 14.42;
        var cx = T.ax.at(t);
        var dragBudget = clamp(((cx / 940) + 0.5), 0.62, 0.98) * 4000000;
        var budget = held ? dragBudget : (t > 14.42 ? 3193000 : 3000000);
        if (t > 14.42) {
            budget = 3193000;
        }
        var budgetP = budget / 4000000;
        var measuredP = GAS.postquest / 4000000;
        var passed = t > 14.44;

        setText(text.big, fmt(passed ? GAS.postquest : countUp(t, 12.3, 0.9, GAS.postquest)));

        setText(text.state, passed ? "pass" : "over");
        if (text.state) {
            text.state.style.color = passed ? "#34d399" : "#fbbf24";
        }

        var fillP = clamp((measuredP - 0.0) * 1.0);
        style(text.fill, "width", (measuredP * 100).toFixed(2) + "%");
        if (passed) {
            style(text.over, "left", "0%");
            style(text.over, "width", "0%");
        } else {
            style(text.over, "left", (budgetP * 100).toFixed(2) + "%");
            style(text.over, "width", ((measuredP - budgetP) * 100).toFixed(2) + "%");
        }

        style(text.handle, "left", (budgetP * 100).toFixed(2) + "%");
        setText(text.handleLabel, fmt(budget));
        setText(text.scaleBudget, "budget " + fmt(budget));
        setText(text.factBudget, fmt(budget));
        setText(text.hash, HASH);
        if (text.hash) text.hash.style.opacity = t > 14.5 ? "1" : "0.25";

        paint(el.report.querySelector(".facts"), vis(t, 12.62, 15.8));
    }

    function sceneLint(t) {
        paint(el.lint, vis(t, 15.84, 19.8, 0.16));

        var head = el.lint.querySelector(".head");
        var code = el.lint.querySelector(".code");
        var fix = el.lint.querySelector(".fix");
        var save = el.lint.querySelector(".save");
        paint(head, vis(t, 15.9, 19.8));
        paint(code, vis(t, 16.15, 19.8));
        paint(text.lintFlag, vis(t, 16.8, 19.8));
        paint(fix, vis(t, 17.3, 19.8));
        paint(save, vis(t, 17.6, 19.8));

        var fixed = t > 17.9;
        if (text.lintCode) {
            if (fixed) {
                text.lintCode.innerHTML = '<span class="kw">for</span> _, e := <span class="kw">range</span> store {\n    batch = <span class="fn">append</span>(batch, e)\n}\n<span class="fn">SetMany</span>(batch, <span class="num">100</span>)';
            } else {
                text.lintCode.innerHTML = '<span class="kw">for</span> _, e := <span class="kw">range</span> store {\n    <span class="fn">Set</span>(e.Key, e)\n}';
            }
        }
        if (text.lintFile) text.lintFile.textContent = fixed ? "tavernledger.gno:42 · bounded" : "tavernledger.gno:42";
        if (text.lintFlag) {
            text.lintFlag.textContent = fixed ? "0 findings" : "1 finding · fail_on = error";
            text.lintFlag.style.color = fixed ? "#34d399" : "#22d3ee";
        }
        if (text.lintFixed) {
            text.lintFixed.textContent = fixed ? "fixed" : "fix: bound the loop";
            text.lintFixed.style.color = fixed ? "#34d399" : "#a9a1c6";
        }

        setText(text.lintSave, fmt(countUp(t, 17.75, 0.85, GAS.saved)));
        if (text.lintSave) text.lintSave.style.opacity = t > 17.75 ? "1" : "0";
    }

    function sceneBoard(t) {
        paint(el.board, vis(t, 19.84, 23.8, 0.16));

        var head = el.board.querySelector(".head");
        var cells = el.board.querySelector(".cells");
        var foot = el.board.querySelector(".foot");
        paint(head, vis(t, 19.9, 23.8));
        paint(cells, vis(t, 20.15, 23.8));
        paint(foot, vis(t, 20.6, 23.8));

        setText(text.boardRealm, "…/budgetboard");
        setText(text.boardHash, HASH);
        setText(text.boardGas, fmt(countUp(t, 20.6, 0.9, GAS.publishTx)));
        setText(text.boardHeight, t > 20.9 ? "height 1643233" : "");

        var hit = flash(null, t, 20.0, 0.9, 1);
        if (t > 20.0 && t < 21.1) {
            style(el.card, "borderColor", "rgba(251,191,36," + (0.3 + 0.5 * hit).toFixed(2) + ")");
        }
    }

    function sceneOutro(t) {
        paint(el.outro, vis(t, 23.84, null, 0.16));

        var brand = el.outro.querySelector(".brand");
        paint(brand, vis(t, 23.95, null));
        paint(el.outro.querySelector(".line"), vis(t, 24.4, null));
        paint(el.outro.querySelector(".meta"), vis(t, 25.0, null));
    }

    /* ------------------------------------------------------------ seek */

    window.seek = function (t) {
        t = Math.max(0, Math.min(DUR, t));

        var w = T.w.at(t);
        var h = T.h.at(t);
        var r = T.r.at(t);
        var z = Math.pow(2, T.z.at(t));

        el.card.style.width = w.toFixed(2) + "px";
        el.card.style.height = h.toFixed(2) + "px";
        el.card.style.borderRadius = r.toFixed(2) + "px";
        el.card.style.left = (-w / 2).toFixed(2) + "px";
        el.card.style.top = (-h / 2).toFixed(2) + "px";
        el.card.style.transform = "scale(" + T.sc.at(t).toFixed(4) + ")";
        el.card.style.setProperty("--acc", accent(t));

        el.world.style.transform = "translate(720px, 720px) scale(" + z.toFixed(5) + ")";

        /* scenes */
        sceneWord(t);
        sceneRealm(t);
        sceneCheck(t);
        sceneReport(t);
        sceneLint(t);
        sceneBoard(t);
        sceneOutro(t);

        /* card border reset outside the flashing scenes */
        if (!(t >= 11.0 && t < 12.0) && !(t >= 20.0 && t < 21.1)) {
            el.card.style.borderColor = "";
        }

        /* cursors: authored in card space, drawn in screen space so the
         arrow and the name pill keep their size at every zoom */
        var ax = 720 + T.ax.at(t) * (w / 940) * z;
        var ay = 720 + T.ay.at(t) * (h / 600) * z;
        var hx = 720 + T.hx.at(t) * (w / 700) * z;
        var hy = 720 + T.hy.at(t) * (h / 340) * z;
        cursor(el.agent, ax, ay, { born: 4.05, die: 24.35 }, t, CLICKS_AGENT);
        cursor(el.human, hx, hy, { born: 0.8, die: 3.9 }, t, CLICKS_HUMAN);

        /* ripple at the agent's click point */
        var clickIdx = -1;
        for (var c = 0; c < CLICKS_AGENT.length; c++) {
            if (t >= CLICKS_AGENT[c]) clickIdx = c;
        }
        if (clickIdx >= 0 && t - CLICKS_AGENT[clickIdx] < 0.45) {
            ripple(t, ax, ay, CLICKS_AGENT[clickIdx], t > 19.9 ? "#fbbf24" : (t > 7.9 && t < 16 ? "#e879f9" : "#22d3ee"));
        } else if (t - CLICKS_HUMAN[0] >= 0 && t - CLICKS_HUMAN[0] < 0.45) {
            ripple(t, hx, hy, CLICKS_HUMAN[0], "#f4f1ff");
        } else {
            el.ripple.style.opacity = "0";
        }

        if (el.debug) {
            el.debug.style.display = window.DEBUG ? "block" : "none";
            el.debug.textContent = "t=" + t.toFixed(3);
        }
    };

    /* ?plate=1 renders only the background, so the grain and the mesh can be
       baked once into out/bg.png and reused by every frame */
    var params = new URLSearchParams(location.search);
    if (params.has("plate")) {
        el.world.style.display = "none";
        el.card.style.display = "none";
        $("hud").style.display = "none";
    }
    if (params.has("css")) {
        $("bgplate").style.display = "none";
    }
    var plate = $("bgplate");
    if (plate) {
        if (plate.complete && plate.naturalWidth > 0) document.body.classList.add("has-plate");
        plate.addEventListener("load", function () { document.body.classList.add("has-plate"); });
        plate.addEventListener("error", function () { plate.style.display = "none"; });
    }

    window.DURATION = DUR;
    window.READY = document.fonts.ready.then(function () {
        window.seek(0);
        return true;
    });
})();
