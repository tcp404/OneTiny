<!DOCTYPE html>
<html lang="zh-CN">

<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="icon" href="/favicon.ico">
    <title>OneTiny - 登录共享空间</title>
    <style>
        :root {
            color-scheme: light;
            --paper: #f2f4f8;
            --surface: #ffffff;
            --ink: #1d293d;
            --muted: #556478;
            --line: #d6dee8;
            --edge: #bcc8d7;
            --deep: #203451;
            --action: #315ac7;
            --action-hover: #2447a5;
            --accent: #bfd5ff;
            --soft: #eaf1ff;
            --danger: #9f382f;
            --mono: ui-monospace, SFMono-Regular, Consolas, "Liberation Mono", monospace;
            font: 15px/1.55 -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif;
            color: var(--ink);
            background: var(--paper);
        }

        * {
            box-sizing: border-box;
        }

        body {
            margin: 0;
            min-height: 100vh;
            display: grid;
            place-items: center;
            padding: clamp(18px, 5vw, 56px) clamp(12px, 5vw, 40px);
            background: var(--paper);
            -webkit-font-smoothing: antialiased;
        }

        h1,
        p {
            margin: 0;
        }

        button,
        input {
            font: inherit;
            color: inherit;
        }

        button {
            cursor: pointer;
        }

        .login-pass {
            width: min(100%, 780px);
            display: grid;
            grid-template-columns: minmax(0, 0.82fr) minmax(0, 1.18fr);
            border: 1px solid var(--line);
            border-radius: 15px;
            overflow: hidden;
            background: var(--surface);
            box-shadow: 0 8px 26px rgba(29, 41, 61, 0.08);
        }

        .pass-stub {
            background: var(--deep);
            color: #f7faff;
            padding: 30px 26px;
            display: flex;
            flex-direction: column;
            justify-content: space-between;
            gap: 18px;
            min-width: 0;
        }

        .pass-tag {
            display: flex;
            align-items: center;
            gap: 7px;
            font-size: 13px;
            font-weight: 600;
            color: #dce7f7;
        }

        .pass-tag svg {
            width: 18px;
            height: 18px;
            color: var(--accent);
            flex: none;
        }

        .pass-art {
            display: block;
            width: 100%;
            max-width: 220px;
            margin: 3px auto;
            color: #cbdcff;
        }

        .pass-caption {
            border-top: 1px dashed #768ca7;
            padding-top: 14px;
            min-width: 0;
        }

        .pass-caption span {
            color: #d5dfef;
            font-size: 12px;
        }

        .pass-caption strong {
            display: block;
            font: 600 17px/1.6 var(--mono);
            letter-spacing: -0.04em;
            overflow-wrap: anywhere;
        }

        .login-form {
            padding: clamp(24px, 4vw, 42px);
            display: grid;
            gap: 17px;
            align-content: center;
            min-width: 0;
        }

        .login-form h1 {
            font-size: 29px;
            letter-spacing: -0.04em;
            margin-bottom: 6px;
        }

        .note {
            color: var(--muted);
            font-size: 13px;
        }

        .field {
            display: grid;
            gap: 6px;
        }

        .field label {
            font-size: 13px;
            font-weight: 600;
        }

        .field input {
            width: 100%;
            height: 43px;
            font-size: 16px;
            border: 1px solid var(--edge);
            border-radius: 7px;
            background: var(--surface);
            padding: 8px 11px;
            outline: none;
        }

        .field input:focus-visible {
            border-color: var(--action);
            outline: 2px solid var(--action);
            outline-offset: 1px;
        }

        .passbox {
            display: flex;
            align-items: center;
            border: 1px solid var(--edge);
            border-radius: 7px;
            background: var(--surface);
            padding-right: 6px;
        }

        .passbox:focus-within {
            border-color: var(--action);
            outline: 2px solid var(--action);
            outline-offset: 1px;
        }

        .passbox input {
            min-width: 0;
            flex: 1;
            border: 0;
            background: none;
            height: 41px;
            outline: none;
        }

        .passbox input:focus-visible {
            outline: none;
        }

        .passbox button {
            min-width: 46px;
            min-height: 34px;
            border: 0;
            border-radius: 6px;
            background: none;
            color: var(--action);
            font-size: 13px;
            font-weight: 600;
        }

        .passbox button:hover {
            background: var(--soft);
        }

        .login-form .err {
            display: none;
            margin-top: -4px;
            padding-left: 9px;
            border-left: 2px solid var(--danger);
            color: var(--danger);
            font-size: 13px;
        }

        .login-form .err:not(:empty) {
            display: block;
        }

        .login-form input[aria-invalid="true"],
        .passbox:has(input[aria-invalid="true"]) {
            border-color: var(--danger);
        }

        .enter {
            width: 100%;
            min-height: 44px;
            padding: 10px 15px;
            border: 1px solid var(--action);
            border-radius: 7px;
            display: inline-flex;
            align-items: center;
            justify-content: space-between;
            gap: 8px;
            background: var(--action);
            color: #fff;
            font-weight: 600;
        }

        .enter:hover:not(:disabled) {
            background: var(--action-hover);
            border-color: var(--action-hover);
        }

        .enter:disabled {
            opacity: 0.55;
            cursor: not-allowed;
        }

        .enter svg {
            width: 18px;
            height: 18px;
        }

        .login-help {
            padding-top: 12px;
            border-top: 1px solid var(--line);
            color: var(--muted);
            font-size: 12px;
        }

        @media (max-width: 640px) {
            body {
                padding: 16px 12px;
                place-items: start center;
            }

            .login-pass {
                grid-template-columns: 1fr;
                max-width: 420px;
                width: 100%;
            }

            .pass-stub {
                flex-direction: row;
                align-items: center;
                padding: 13px 16px;
                gap: 10px;
            }

            .pass-art,
            .pass-caption span {
                display: none;
            }

            .pass-caption {
                border: 0;
                padding: 0;
                margin-left: auto;
            }

            .pass-caption strong {
                font-size: 12px;
            }

            .pass-tag {
                font-size: 12px;
            }

            .login-form {
                padding: 22px 18px 24px;
                gap: 14px;
            }

            .login-form h1 {
                font-size: 24px;
            }
        }
    </style>
</head>

<body>
    <section class="login-pass" aria-labelledby="loginTitle">
        <div class="pass-stub">
            <div class="pass-tag">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                    <path d="M12 3 4.5 6v5c0 5 3 8 7.5 10 4.5-2 7.5-5 7.5-10V6L12 3Zm-3 9 2 2 4-5"></path>
                </svg>
                受保护的共享
            </div>
            <svg class="pass-art" viewBox="0 0 210 135" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" aria-hidden="true">
                <path d="M26 48V29h44l11 10h85v63H26z" opacity=".6"></path>
                <path d="M22 51h51l9 9h89l-13 49H26z" fill="#203451"></path>
                <path d="M41 94h53" stroke-dasharray="4 5"></path>
                <g transform="translate(126 55)">
                    <rect x="0" y="18" width="39" height="33" rx="6" fill="#bfd5ff" stroke="#bfd5ff"></rect>
                    <path d="M9 18v-6a10 10 0 0 1 20 0v6" stroke="#eaf1ff" stroke-width="4"></path>
                    <path d="M20 31v8" stroke="#203451" stroke-width="3"></path>
                </g>
            </svg>
            <div class="pass-caption">
                <span>你正在访问的设备</span>
                <strong id="device">-</strong>
            </div>
        </div>

        <form id="loginForm" class="login-form" novalidate autocomplete="off">
            <div>
                <h1 id="loginTitle">登录共享空间</h1>
                <p class="note">使用共享者提供的账号和密码访问文件。</p>
            </div>
            <label class="field" for="username">共享账号
                <input id="username" name="username" type="text" required spellcheck="false" autocapitalize="none" autocomplete="off" placeholder="输入共享账号" aria-describedby="loginError">
            </label>
            <div class="field">
                <label for="password">密码</label>
                <div class="passbox">
                    <input id="password" name="password" type="password" required autocomplete="off" placeholder="输入共享密码" aria-describedby="loginError">
                    <button type="button" id="togglePassword" aria-controls="password" aria-label="显示密码" aria-pressed="false">显示</button>
                </div>
            </div>
            <p class="err" id="loginError" role="alert"></p>
            <button class="enter" id="submit" type="submit">
                <span>进入共享</span>
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                    <path d="M4 12h15m-6-6 6 6-6 6"></path>
                </svg>
            </button>
            <p class="login-help">没有共享账号？请联系发给你地址的人。</p>
        </form>
    </section>

    <script>
        (function () {
            var device = document.getElementById("device");
            if (device) device.textContent = window.location.host || "本机共享";
            var form = document.getElementById("loginForm");
            var username = document.getElementById("username");
            var password = document.getElementById("password");
            var error = document.getElementById("loginError");
            var submit = document.getElementById("submit");
            var toggle = document.getElementById("togglePassword");

            function clearError() {
                username.removeAttribute("aria-invalid");
                password.removeAttribute("aria-invalid");
                error.textContent = "";
            }

            function fail(message, field) {
                error.textContent = message;
                (field || password).setAttribute("aria-invalid", "true");
                (field || password).focus();
                if (field === password) password.select();
            }

            toggle.addEventListener("click", function () {
                var show = password.type === "password";
                password.type = show ? "text" : "password";
                toggle.textContent = show ? "隐藏" : "显示";
                toggle.setAttribute("aria-label", show ? "隐藏密码" : "显示密码");
                toggle.setAttribute("aria-pressed", show ? "true" : "false");
            });

            [username, password].forEach(function (input) {
                input.addEventListener("input", clearError);
            });

            form.addEventListener("submit", function (event) {
                event.preventDefault();
                clearError();
                if (!username.value.trim()) {
                    fail("请输入共享账号。", username);
                    return;
                }
                if (!password.value) {
                    fail("请输入密码。", password);
                    return;
                }
                var data = new FormData();
                data.append("username", username.value);
                data.append("password", password.value);
                submit.disabled = true;
                var xhr = new XMLHttpRequest();
                xhr.timeout = 8000;
                xhr.onload = function () {
                    submit.disabled = false;
                    var result = null;
                    try {
                        result = JSON.parse(xhr.responseText);
                    } catch (e) {
                        result = null;
                    }
                    if (xhr.status === 200 && result && result.code === 1) {
                        window.location.href = "/file/";
                        return;
                    }
                    if (xhr.status === 200 && result) {
                        fail(result.message === "登录失败" ? "账号或密码不正确，请重新输入。" : result.message);
                        return;
                    }
                    fail(result && result.message ? result.message : "暂时无法登录，请稍后重试。");
                };
                xhr.onerror = function () {
                    submit.disabled = false;
                    fail("无法连接共享服务，请确认对方仍在共享。");
                };
                xhr.ontimeout = function () {
                    submit.disabled = false;
                    fail("登录超时，请检查网络后重试。");
                };
                xhr.open("POST", "/login", true);
                xhr.send(data);
            });
        })();
    </script>
</body>

</html>
