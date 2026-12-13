<!DOCTYPE html>
<html lang="zh-CN">

<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="icon" href="/favicon.ico">
    <title>OneTiny - 临时列表</title>
    <style>
        :root {
            color-scheme: light;
            --paper: #f2f4f8;
            --surface: #ffffff;
            --ink: #1d293d;
            --muted: #556478;
            --line: #d6dee8;
            --line-soft: #e7edf2;
            --edge: #bcc8d7;
            --deep: #203451;
            --action: #315ac7;
            --action-hover: #2447a5;
            --soft: #eaf1ff;
            --selected: #dce8ff;
            --mist: #f5f7fb;
            --danger: #9f382f;
            --success: #246449;
            --mono: ui-monospace, SFMono-Regular, Consolas, "Liberation Mono", monospace;
        }

        * {
            box-sizing: border-box;
        }

        body {
            margin: 0;
            min-height: 100vh;
            background: var(--paper);
            color: var(--ink);
            font: 14px/1.5 -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif;
            -webkit-font-smoothing: antialiased;
        }

        a {
            color: inherit;
            text-decoration: none;
        }

        button,
        input,
        textarea {
            font: inherit;
            color: inherit;
        }

        button {
            cursor: pointer;
        }

        .sprite {
            position: absolute;
            width: 0;
            height: 0;
            overflow: hidden;
        }

        .icon {
            width: 16px;
            height: 16px;
            flex: none;
            fill: none;
            stroke: currentColor;
            stroke-width: 1.7;
            stroke-linecap: round;
            stroke-linejoin: round;
        }

        .frame {
            width: min(1180px, calc(100vw - 32px));
            margin: 22px auto 40px;
            background: var(--surface);
            border: 1px solid var(--line);
            border-radius: 12px;
            overflow: hidden;
            box-shadow: 0 10px 26px rgba(29, 41, 61, 0.07);
        }

        .browser-head {
            display: flex;
            align-items: center;
            justify-content: space-between;
            gap: 14px;
            padding: 18px 26px;
            border-bottom: 1px solid var(--line);
        }

        .brand {
            display: flex;
            align-items: center;
            gap: 10px;
            min-width: 0;
        }

        .brand-logo {
            width: 34px;
            height: 34px;
            border-radius: 8px;
            display: block;
            flex: none;
            object-fit: contain;
        }

        .brand strong {
            font-size: 20px;
            letter-spacing: -0.03em;
        }

        .chip {
            display: inline-flex;
            align-items: center;
            gap: 6px;
            padding: 5px 11px;
            border-radius: 20px;
            background: var(--mist);
            color: var(--muted);
            font-size: 12px;
            font-weight: 600;
            white-space: nowrap;
        }

        .chip .icon {
            width: 14px;
            height: 14px;
            color: var(--action);
        }

        .clientbody {
            padding: 26px 32px 34px;
        }

        .title-line {
            display: flex;
            align-items: flex-start;
            justify-content: space-between;
            gap: 16px;
            margin-bottom: 16px;
        }

        .kicker {
            display: block;
            color: var(--muted);
            font: 650 10px/1.5 var(--mono);
            letter-spacing: 0.14em;
            margin-bottom: 4px;
        }

        .title-line h1 {
            margin: 0 0 6px;
            font-size: 36px;
            line-height: 1.2;
            letter-spacing: -0.05em;
        }

        .note {
            margin: 0;
            color: var(--muted);
            font-size: 14px;
        }

        .clientnav {
            display: flex;
            gap: 20px;
            border-bottom: 1px solid var(--line);
            margin-bottom: 18px;
        }

        .clientnav a {
            padding: 9px 2px;
            border-bottom: 2px solid transparent;
            color: var(--muted);
            font-size: 14px;
            font-weight: 600;
        }

        .clientnav a:hover {
            color: var(--ink);
        }

        .clientnav a[aria-current="page"] {
            color: var(--ink);
            border-bottom-color: var(--ink);
        }

        .error {
            margin-bottom: 14px;
            padding: 9px 12px;
            border-left: 3px solid var(--danger);
            border-radius: 6px;
            background: #fbece9;
            color: var(--danger);
            font-size: 13px;
        }

        .button {
            min-height: 38px;
            display: inline-flex;
            align-items: center;
            justify-content: center;
            gap: 7px;
            padding: 0 13px;
            border: 1px solid var(--line);
            border-radius: 7px;
            background: var(--surface);
            color: var(--ink);
            font-size: 13px;
            font-weight: 600;
            white-space: nowrap;
        }

        .button:hover {
            background: var(--soft);
        }

        .button.primary {
            background: var(--action);
            border-color: var(--action);
            color: #fff;
        }

        .button.primary:hover {
            background: var(--action-hover);
            border-color: var(--action-hover);
        }

        .composer {
            display: grid;
            gap: 10px;
            margin-bottom: 14px;
            padding: 18px;
            border: 1px solid var(--line);
            border-radius: 10px;
            background: var(--surface);
        }

        .composer h2 {
            margin: 0;
            font-size: 17px;
            letter-spacing: -0.02em;
        }

        .composer textarea {
            width: 100%;
            min-height: 76px;
            padding: 10px 11px;
            border: 1px solid var(--edge);
            border-radius: 8px;
            background: var(--mist);
            font-size: 14px;
            resize: vertical;
            outline: none;
        }

        .composer textarea:focus-visible {
            border-color: var(--action);
            outline: 2px solid var(--action);
            outline-offset: 1px;
        }

        .actions {
            display: flex;
            align-items: center;
            gap: 14px;
            flex-wrap: wrap;
            margin-top: 2px;
        }

        .link {
            display: inline-flex;
            align-items: center;
            gap: 7px;
            padding: 6px 0;
            border: 0;
            background: none;
            color: var(--deep);
            font-size: 13px;
            font-weight: 650;
            cursor: pointer;
        }

        .link:hover {
            text-decoration: underline;
        }

        .link .icon {
            width: 15px;
            height: 15px;
        }

        .scratch-list {
            display: grid;
            gap: 12px;
        }

        .item-card {
            padding: 18px;
            border: 1px solid var(--line);
            border-radius: 10px;
            background: var(--surface);
        }

        .scratch-card {
            display: grid;
            gap: 10px;
        }

        .scratch-text {
            margin: 0;
            white-space: pre-wrap;
            overflow-wrap: anywhere;
            font-size: 14px;
            line-height: 1.6;
        }

        .image-preview {
            display: block;
            width: auto;
            max-width: 100%;
            max-height: 160px;
            object-fit: contain;
            border-radius: 8px;
            background: var(--mist);
        }

        .empty-note {
            color: var(--muted);
            font-size: 13px;
        }

        .visually-hidden {
            position: absolute;
            width: 1px;
            height: 1px;
            opacity: 0;
            overflow: hidden;
        }

        @media (max-width: 720px) {
            .frame {
                width: 100%;
                margin: 0;
                border: 0;
                border-radius: 0;
                box-shadow: none;
            }

            .browser-head {
                padding: 14px 16px;
            }

            .clientbody {
                padding: 18px 14px 28px;
            }

            .title-line h1 {
                font-size: 28px;
            }

            .composer,
            .items {
                grid-template-columns: minmax(0, 1fr);
            }

            .clientnav {
                gap: 16px;
            }
        }
    </style>
</head>

<body>
    <svg class="sprite" aria-hidden="true" focusable="false">
        <symbol id="i-folder" viewBox="0 0 24 24"><path d="M3 7V5h6l2 2h10v12H3V7Z"/></symbol>
        <symbol id="i-net" viewBox="0 0 24 24"><path d="M8 4h8v6H8z"/><path d="M3 16h6v5H3z"/><path d="M15 16h6v5h-6z"/><path d="M12 10v3H6v3m6-3h6v3"/></symbol>
        <symbol id="i-copy" viewBox="0 0 24 24"><path d="M8 7h11v14H8z"/><path d="M5 16H3V3h12v1"/></symbol>
        <symbol id="i-down" viewBox="0 0 24 24"><path d="M12 3v13m-5-5 5 5 5-5"/><path d="M4 16v4h16v-4"/></symbol>
    </svg>

    <main class="frame" id="scratchPage">
        <header class="browser-head">
            <a class="brand" href="/file/?action=view">
                <img class="brand-logo" src="/logo.png" alt="OneTiny">
                <strong>OneTiny</strong>
            </a>
            <span class="chip"><svg class="icon"><use href="#i-net"></use></svg>局域网共享</span>
        </header>

        <section class="clientbody">
            <div class="title-line">
                <div>
                    <span class="kicker">临时列表　/　SCRATCH SPACE</span>
                    <h1>临时列表</h1>
                    <p class="note">跨设备传一段文字或一张图；退出 OneTiny 后不保留。</p>
                </div>
            </div>

            <nav class="clientnav" aria-label="客户端导航">
                <a href="/file/?action=view">文件</a>
                <a href="/scratch/" aria-current="page">临时列表</a>
            </nav>

            {{if .error}}
            <div class="error" role="alert">{{.error}}</div>
            {{end}}

            <section class="composer" aria-label="新增临时内容">
                <h2>跨设备传一段文字或一张图</h2>
                <p class="note">临时列表不写入共享文件夹，退出 OneTiny 后不保留。</p>
                <form action="/scratch/items" method="post" data-text-form>
                    <input type="hidden" name="kind" value="text">
                    <textarea name="text" rows="2" maxlength="2000" placeholder="粘贴要在另一台设备上使用的文字…" aria-label="临时文本"></textarea>
                    <div class="actions">
                        <button class="button primary" type="submit">添加文本</button>
                        <label class="button" for="scratchImage">添加图片</label>
                    </div>
                </form>
                <form action="/scratch/items" method="post" enctype="multipart/form-data" data-image-form>
                    <input type="hidden" name="kind" value="image">
                    <input class="visually-hidden" id="scratchImage" type="file" name="image" accept="image/png,image/jpeg,image/gif,image/webp" data-image-input>
                </form>
            </section>

            {{if .items}}
            <div class="scratch-list">
                {{range $item := .items}}
                <article class="item-card scratch-card">
                    <span class="kicker">{{if eq $item.Kind "image"}}图片 / IMAGE{{else}}文本 / TEXT{{end}}</span>
                    {{if eq $item.Kind "image"}}
                    <img class="image-preview" src="/scratch/items/{{$item.ID}}" alt="临时图片">
                    {{else}}
                    <p class="scratch-text" data-copy-source>{{printf "%s" $item.Preview}}</p>
                    {{end}}
                    <div class="actions">
                        {{if ne $item.Kind "image"}}
                        <button class="link" type="button" data-copy-button data-copy-url="/scratch/items/{{$item.ID}}"><svg class="icon"><use href="#i-copy"></use></svg>复制文本</button>
                        {{end}}
                        <a class="link" href="/scratch/items/{{$item.ID}}?download=1"><svg class="icon"><use href="#i-down"></use></svg>{{if eq $item.Kind "image"}}下载图片{{else}}下载文本{{end}}</a>
                    </div>
                </article>
                {{end}}
            </div>
            {{else}}
            <p class="empty-note">还没有内容。粘贴文字或选择图片后，会出现在这里。</p>
            {{end}}
        </section>
    </main>

    <script>
        (function () {
            function postForm(formData) {
                return window.fetch("/scratch/items", {
                    method: "POST",
                    headers: { "Accept": "application/json" },
                    body: formData
                }).then(function (response) {
                    if (response.status === 401) {
                        throw new Error("登录状态已失效，请刷新页面重新登录");
                    }
                    if (!response.ok) {
                        return response.json().catch(function () {
                            return {};
                        }).then(function (payload) {
                            throw new Error(payload.error || "添加失败");
                        });
                    }
                    return response.json().then(function (payload) {
                        // A 2xx alone is not proof of success; the server must
                        // hand back the new item id before the list is refreshed.
                        if (!payload || !payload.id) {
                            throw new Error("添加失败，请重试");
                        }
                        window.location.reload();
                    }, function () {
                        throw new Error("添加失败，请重试");
                    });
                });
            }

            function postText(text) {
                var formData = new window.FormData();
                formData.append("kind", "text");
                formData.append("text", text);
                return postForm(formData);
            }

            function postImage(file) {
                var formData = new window.FormData();
                formData.append("kind", "image");
                formData.append("image", file, file.name || "clipboard-image");
                return postForm(formData);
            }

            function showSubmitError(error) {
                window.alert((error && error.message) || "添加失败");
            }

            function copyTextFallback(text) {
                return new Promise(function (resolve, reject) {
                    var textarea = document.createElement("textarea");
                    var active = document.activeElement;
                    textarea.value = text;
                    textarea.setAttribute("readonly", "");
                    textarea.style.position = "fixed";
                    textarea.style.left = "-9999px";
                    textarea.style.top = "0";
                    textarea.style.opacity = "0";
                    document.body.appendChild(textarea);
                    textarea.focus();
                    textarea.select();
                    textarea.setSelectionRange(0, textarea.value.length);
                    try {
                        if (!document.execCommand("copy")) {
                            throw new Error("copy command failed");
                        }
                        resolve();
                    } catch (error) {
                        reject(error);
                    } finally {
                        document.body.removeChild(textarea);
                        if (active && active.focus) {
                            active.focus();
                        }
                    }
                });
            }

            function copyText(text) {
                if (window.navigator && window.navigator.clipboard && window.navigator.clipboard.writeText) {
                    return window.navigator.clipboard.writeText(text).catch(function () {
                        return copyTextFallback(text);
                    });
                }
                return copyTextFallback(text);
            }

            function isEditableFocused() {
                var active = document.activeElement;
                if (!active) {
                    return false;
                }
                if (active.isContentEditable) {
                    return true;
                }
                var editable = active.closest ? active.closest("[contenteditable]") : null;
                if (editable && editable.getAttribute("contenteditable") !== "false") {
                    return true;
                }
                var tag = active.tagName;
                return tag === "TEXTAREA" || tag === "INPUT" || tag === "SELECT";
            }

            document.addEventListener("paste", function (event) {
                var clipboard = event.clipboardData;
                if (!clipboard) {
                    return;
                }
                if (isEditableFocused()) {
                    return;
                }

                var items = Array.prototype.slice.call(clipboard.items || []);
                for (var i = 0; i < items.length; i += 1) {
                    if (items[i].type && items[i].type.indexOf("image/") === 0) {
                        var file = items[i].getAsFile();
                        if (file) {
                            event.preventDefault();
                            postImage(file).catch(showSubmitError);
                            return;
                        }
                    }
                }

                var text = clipboard.getData("text/plain");
                if (text) {
                    event.preventDefault();
                    postText(text).catch(showSubmitError);
                }
            });

            document.addEventListener("click", function (event) {
                var button = event.target.closest("[data-copy-button]");
                if (!button) {
                    return;
                }
                var copyUrl = button.getAttribute("data-copy-url");
                var card = button.closest(".item-card");
                var source = card ? card.querySelector("[data-copy-source]") : null;
                var textPromise = copyUrl
                    ? window.fetch(copyUrl).then(function (response) {
                        if (!response.ok) {
                            throw new Error("复制失败");
                        }
                        return response.text();
                    })
                    : Promise.resolve(source ? (typeof source.value === "string" ? source.value : source.textContent) : "");
                textPromise.then(function (text) {
                    return copyText(text);
                }).then(function () {
                    button.setAttribute("data-copy-done", "true");
                    button.textContent = "已复制";
                    window.setTimeout(function () {
                        button.removeAttribute("data-copy-done");
                        button.textContent = "复制文本";
                    }, 1400);
                }).catch(function () {
                    window.alert("复制失败");
                });
            });
        })();

        (function () {
            var input = document.querySelector("[data-image-input]");
            if (!input) {
                return;
            }
            input.addEventListener("change", function () {
                if (input.files && input.files.length) {
                    input.form.submit();
                }
            });
        })();
        </script>
</body>

</html>
