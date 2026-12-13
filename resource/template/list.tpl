<!DOCTYPE html>
<html lang="zh-CN">

<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="icon" href="/favicon.ico">
    <title>OneTiny - {{- .pathTitle -}}</title>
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

        [hidden] {
            display: none !important;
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

        .title-copy {
            min-width: 0;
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
            overflow-wrap: anywhere;
        }

        .note {
            margin: 0;
            color: var(--muted);
            font-size: 14px;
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

        .button.is-disabled {
            opacity: 0.5;
            pointer-events: none;
        }

        .clientnav {
            display: flex;
            gap: 20px;
            border-bottom: 1px solid var(--line);
            margin-bottom: 16px;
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

        .crumb {
            display: flex;
            align-items: center;
            gap: 8px;
            flex-wrap: wrap;
            margin-bottom: 12px;
            color: var(--muted);
            font-size: 13px;
        }

        .crumb > .icon {
            color: var(--muted);
        }

        .breadcrumbs {
            display: flex;
            align-items: center;
            gap: 6px;
            flex-wrap: wrap;
            min-width: 0;
        }

        .breadcrumb-link:hover {
            color: var(--action);
            text-decoration: underline;
            text-underline-offset: 3px;
        }

        .breadcrumb-current {
            color: var(--ink);
            font-weight: 600;
        }

        .breadcrumb-separator {
            color: var(--edge);
        }

        .crumb small {
            color: var(--muted);
            font-size: 12px;
        }

        .toolbar {
            display: flex;
            align-items: center;
            justify-content: space-between;
            gap: 12px;
            margin-bottom: 14px;
            flex-wrap: wrap;
        }

        .search {
            display: flex;
            align-items: center;
            gap: 8px;
            flex: 1 1 260px;
            max-width: 420px;
            min-height: 38px;
            padding: 0 10px;
            border: 1px solid var(--line);
            border-radius: 7px;
            background: var(--surface);
        }

        .search:focus-within {
            border-color: var(--action);
            outline: 2px solid var(--action);
            outline-offset: 1px;
        }

        .search .icon {
            color: var(--muted);
        }

        .search input {
            flex: 1;
            min-width: 0;
            height: 36px;
            border: 0;
            outline: none;
            background: none;
            font-size: 13px;
        }

        .shortcut {
            padding: 1px 5px;
            border: 1px solid var(--line);
            border-radius: 4px;
            color: var(--muted);
            font-size: 11px;
            white-space: nowrap;
        }

        .view-switch {
            display: flex;
            gap: 4px;
            padding: 3px;
            border: 1px solid var(--line);
            border-radius: 7px;
            background: var(--paper);
        }

        .view-button {
            width: 32px;
            height: 30px;
            display: grid;
            place-items: center;
            border: 0;
            border-radius: 5px;
            background: none;
            color: var(--muted);
        }

        .view-button:hover {
            color: var(--ink);
        }

        .view-button.is-active {
            background: var(--surface);
            color: var(--ink);
            box-shadow: 0 1px 2px rgba(29, 41, 61, 0.12);
        }

        .content-panel {
            border: 1px solid var(--line);
            border-radius: 10px;
            overflow: hidden;
            background: var(--surface);
        }

        .filehead,
        .file {
            display: grid;
            grid-template-columns: minmax(0, 1fr) 110px 120px;
            gap: 12px;
            align-items: center;
            padding: 0 16px;
        }

        .filehead {
            min-height: 38px;
            background: var(--mist);
            color: var(--muted);
            font-size: 12px;
            font-weight: 600;
        }

        .filehead .actions-col {
            text-align: right;
        }

        .file {
            min-height: 58px;
            border-top: 1px solid var(--line-soft);
            cursor: pointer;
        }

        .file:hover {
            background: var(--soft);
        }

        .file-main {
            display: flex;
            align-items: center;
            gap: 11px;
            min-width: 0;
        }

        .fileicon {
            width: 34px;
            height: 34px;
            border-radius: 8px;
            display: grid;
            place-items: center;
            flex: none;
            background: var(--mist);
            color: var(--muted);
        }

        .fileicon.folder {
            background: var(--selected);
            color: #3a5e9c;
        }

        .fileicon .icon {
            width: 17px;
            height: 17px;
        }

        .file-name {
            font-size: 14px;
            font-weight: 600;
            overflow: hidden;
            text-overflow: ellipsis;
            white-space: nowrap;
        }

        .file-size {
            font: 12px/1.4 var(--mono);
            color: var(--muted);
        }

        .file-action {
            display: flex;
            justify-content: flex-end;
        }

        .download-link {
            display: inline-flex;
            align-items: center;
            gap: 6px;
            padding: 6px 8px;
            border-radius: 6px;
            font-size: 13px;
            font-weight: 600;
        }

        .download-link:hover {
            background: var(--soft);
            color: var(--action);
        }

        .download-link .icon {
            width: 15px;
            height: 15px;
            color: var(--muted);
        }

        .grid-view {
            display: none;
            grid-template-columns: repeat(3, minmax(0, 1fr));
            gap: 12px;
            padding: 16px;
        }

        .view-grid .list-view {
            display: none;
        }

        .view-grid .grid-view {
            display: grid;
        }

        .grid-card {
            display: flex;
            flex-direction: column;
            justify-content: space-between;
            gap: 12px;
            min-height: 118px;
            padding: 14px;
            border: 1px solid var(--line);
            border-radius: 9px;
            cursor: pointer;
        }

        .grid-card:hover {
            background: var(--mist);
        }

        .grid-top {
            display: flex;
            align-items: center;
            justify-content: space-between;
            gap: 8px;
        }

        .grid-meta {
            color: var(--muted);
            font: 11px/1.4 var(--mono);
        }

        .grid-name {
            margin-top: 8px;
            font-size: 14px;
            font-weight: 600;
            overflow-wrap: anywhere;
        }

        .grid-actions {
            display: flex;
            justify-content: flex-end;
        }

        .empty-state {
            display: none;
            padding: 44px 16px;
            text-align: center;
            color: var(--muted);
        }

        .has-no-results .empty-state {
            display: block;
        }

        .upload-dialog {
            width: min(440px, calc(100vw - 28px));
            padding: 0;
            border: 1px solid var(--line);
            border-radius: 14px;
            background: var(--surface);
            color: var(--ink);
            box-shadow: 0 18px 50px rgba(20, 33, 54, 0.24);
        }

        .upload-dialog::backdrop {
            background: rgba(23, 40, 63, 0.42);
        }

        .upload-dialog header {
            display: flex;
            align-items: center;
            justify-content: space-between;
            gap: 10px;
            padding: 20px 22px 2px;
        }

        .upload-dialog h2 {
            margin: 0;
            font-size: 21px;
            letter-spacing: -0.03em;
        }

        .upload-close {
            width: 32px;
            height: 32px;
            border: 0;
            border-radius: 7px;
            background: none;
            color: var(--muted);
            font-size: 22px;
            line-height: 1;
        }

        .upload-close:hover {
            background: var(--mist);
        }

        .upload-note {
            margin: 0;
            padding: 2px 22px 0;
            color: var(--muted);
            font-size: 13px;
            overflow-wrap: anywhere;
        }

        .upload-form {
            display: grid;
            gap: 12px;
            padding: 16px 22px 22px;
        }

        .file-input {
            position: absolute;
            width: 1px;
            height: 1px;
            opacity: 0;
            overflow: hidden;
        }

        .upload-pick {
            display: flex;
            align-items: center;
            gap: 10px;
            padding: 14px;
            border: 1px dashed var(--edge);
            border-radius: 10px;
            background: var(--mist);
        }

        .upload-pick .icon {
            width: 26px;
            height: 26px;
            color: var(--action);
        }

        .file-picker-name {
            flex: 1;
            min-width: 0;
            color: var(--muted);
            font-size: 13px;
            overflow: hidden;
            text-overflow: ellipsis;
            white-space: nowrap;
        }

        .upload-basic {
            display: flex;
            align-items: center;
            gap: 7px;
            color: var(--muted);
            font-size: 13px;
        }

        .upload-feedback {
            border-top: 1px solid var(--line);
            padding-top: 10px;
        }

        .upload-status-line {
            display: flex;
            align-items: center;
            justify-content: space-between;
            gap: 10px;
            color: var(--muted);
            font-size: 12px;
        }

        .upload-status-line.is-error {
            color: var(--danger);
        }

        .upload-status-line.is-success {
            color: var(--success);
        }

        .upload-progress {
            height: 6px;
            margin-top: 7px;
            border-radius: 3px;
            background: var(--line);
            overflow: hidden;
        }

        .upload-progress-bar {
            display: block;
            width: 0;
            height: 100%;
            background: var(--action);
            transition: width 0.2s ease;
        }

        .upload-actions {
            display: flex;
            justify-content: flex-end;
            gap: 8px;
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

            .title-line {
                flex-direction: column;
                align-items: stretch;
                gap: 12px;
            }

            .title-line h1 {
                font-size: 28px;
            }

            .clientnav {
                gap: 16px;
            }

            .toolbar {
                flex-direction: column;
                align-items: stretch;
            }

            .search {
                max-width: none;
                flex: auto;
            }

            .shortcut {
                display: none;
            }

            .view-switch {
                align-self: flex-start;
            }

            .filehead,
            .file {
                grid-template-columns: minmax(0, 1fr) auto;
                gap: 8px;
                padding: 0 12px;
            }

            .filehead span:nth-child(2),
            .file-size {
                display: none;
            }

            .grid-view {
                grid-template-columns: repeat(2, minmax(0, 1fr));
                padding: 12px;
            }

            .upload-pick {
                flex-wrap: wrap;
            }

            .file-picker-name {
                flex-basis: 100%;
            }
        }
    </style>
</head>

<body>
    <svg class="sprite" aria-hidden="true" focusable="false">
        <symbol id="i-folder" viewBox="0 0 24 24"><path d="M3 7V5h6l2 2h10v12H3V7Z"/></symbol>
        <symbol id="i-file" viewBox="0 0 24 24"><path d="M6 3h8l4 5v13H6z"/><path d="M14 3v6h4m-9 4h6m-6 4h4"/></symbol>
        <symbol id="i-net" viewBox="0 0 24 24"><path d="M8 4h8v6H8z"/><path d="M3 16h6v5H3z"/><path d="M15 16h6v5h-6z"/><path d="M12 10v3H6v3m6-3h6v3"/></symbol>
        <symbol id="i-search" viewBox="0 0 24 24"><path d="M10 17a7 7 0 1 0 0-14 7 7 0 0 0 0 14Zm5-2 6 6"/></symbol>
        <symbol id="i-list" viewBox="0 0 24 24"><path d="M4 6h2m3 0h11M4 12h2m3 0h11M4 18h2m3 0h11"/></symbol>
        <symbol id="i-grid" viewBox="0 0 24 24"><path d="M3 3h7v7H3z"/><path d="M14 3h7v7h-7z"/><path d="M3 14h7v7H3z"/><path d="M14 14h7v7h-7z"/></symbol>
        <symbol id="i-up" viewBox="0 0 24 24"><path d="M12 16V3m-5 5 5-5 5 5"/><path d="M4 15v5h16v-5"/></symbol>
        <symbol id="i-down" viewBox="0 0 24 24"><path d="M12 3v13m-5-5 5 5 5-5"/><path d="M4 16v4h16v-4"/></symbol>
        <symbol id="i-zip" viewBox="0 0 24 24"><path d="M3 7V5h6l2 2h10v12H3V7Z"/><path d="M10 11v2m0 3v2"/></symbol>
    </svg>

    <main class="frame view-list" id="fileBrowser">
        <header class="browser-head">
            <a class="brand" href="/file/?action=view">
                <img class="brand-logo" src="/logo.png" alt="OneTiny">
                <strong>OneTiny</strong>
            </a>
            <span class="chip"><svg class="icon"><use href="#i-net"></use></svg>局域网共享</span>
        </header>

        <section class="clientbody">
            <div class="title-line">
                <div class="title-copy">
                    <span class="kicker">共享文件夹　/　SHARED SPACE</span>
                    <h1>{{range $crumb := .breadcrumbs}}{{if $crumb.Current}}{{$crumb.Name}}{{end}}{{end}}</h1>
                    <p class="note">{{if .upload}}可浏览、下载，也可上传到当前目录。{{else}}当前为只读共享，可浏览和下载文件。{{end}}</p>
                </div>
                {{if .upload}}<button class="button primary" type="button" id="openUpload"><svg class="icon"><use href="#i-up"></use></svg>上传文件</button>{{end}}
            </div>

            <nav class="clientnav" aria-label="客户端导航">
                {{range $crumb := .breadcrumbs}}{{if $crumb.Current}}<a href="{{$crumb.URL}}" aria-current="page">文件</a>{{end}}{{end}}
                <a href="/scratch/">临时列表</a>
            </nav>

            <div class="crumb">
                <svg class="icon"><use href="#i-folder"></use></svg>
                <nav class="breadcrumbs" aria-label="面包屑">
                    {{range $i, $crumb := .breadcrumbs}}
                    {{if $i}}<span class="breadcrumb-separator" aria-hidden="true">/</span>{{end}}
                    {{if $crumb.Current}}
                    <span class="breadcrumb-current" aria-current="page">{{$crumb.Name}}</span>
                    {{else}}
                    <a class="breadcrumb-link" href="{{$crumb.URL}}">{{$crumb.Name}}</a>
                    {{end}}
                    {{end}}
                </nav>
                <small>· <span data-visible-count>{{len .files}}</span> / <span data-total-count>{{len .files}}</span> 项</small>
            </div>

            <div class="toolbar">
                <label class="search" for="fileSearch">
                    <svg class="icon"><use href="#i-search"></use></svg>
                    <input id="fileSearch" type="search" data-shortcut="mod+k" placeholder="搜索当前目录中的文件或文件夹" aria-label="搜索当前目录">
                    <span class="shortcut">Ctrl / Cmd + K</span>
                </label>
                <div class="view-switch" aria-label="切换视图">
                    <button class="view-button is-active" type="button" data-view-toggle="list" aria-label="列表视图" aria-pressed="true"><svg class="icon"><use href="#i-list"></use></svg></button>
                    <button class="view-button" type="button" data-view-toggle="grid" aria-label="网格视图" aria-pressed="false"><svg class="icon"><use href="#i-grid"></use></svg></button>
                </div>
            </div>

            <section class="content-panel" data-file-list>
                <div class="list-view" aria-label="列表视图">
                    <div class="filehead">
                        <span>名称</span>
                        <span>大小</span>
                        <span class="actions-col">操作</span>
                    </div>

                    {{range $f := .files}}
                    <div class="file" role="link" tabindex="0" data-open-url="{{$f.URLRelPath}}?action=view" data-file-entry data-countable data-search-text="{{$f.Name}}">
                        <div class="file-main">
                            <span class="fileicon {{if $f.IsDir}}folder{{end}}">
                                <svg class="icon"><use href="#i-{{if $f.IsDir}}folder{{else}}file{{end}}"></use></svg>
                            </span>
                            <span class="file-name">{{$f.Name}}</span>
                        </div>
                        <span class="file-size">{{if $f.IsDir}}—{{else}}{{$f.Size}}{{end}}</span>
                        <span class="file-action">
                            <a class="download-link" href="{{$f.URLRelPath}}?action=dl" download="{{$f.Name}}" data-download-link>
                                <svg class="icon"><use href="#i-{{if $f.IsDir}}zip{{else}}down{{end}}"></use></svg>{{if $f.IsDir}}打包 ZIP{{else}}下载{{end}}
                            </a>
                        </span>
                    </div>
                    {{end}}
                </div>

                <div class="grid-view" aria-label="网格视图">
                    {{range $f := .files}}
                    <article class="grid-card" role="link" tabindex="0" data-open-url="{{$f.URLRelPath}}?action=view" data-file-entry data-countable data-search-text="{{$f.Name}}">
                        <div>
                            <div class="grid-top">
                                <span class="fileicon {{if $f.IsDir}}folder{{end}}">
                                    <svg class="icon"><use href="#i-{{if $f.IsDir}}folder{{else}}file{{end}}"></use></svg>
                                </span>
                                <span class="grid-meta">{{if $f.IsDir}}目录{{else}}{{$f.Size}}{{end}}</span>
                            </div>
                            <div class="grid-name">{{$f.Name}}</div>
                        </div>
                        <div class="grid-actions">
                            <a class="download-link" href="{{$f.URLRelPath}}?action=dl" download="{{$f.Name}}" data-download-link>
                                <svg class="icon"><use href="#i-{{if $f.IsDir}}zip{{else}}down{{end}}"></use></svg>{{if $f.IsDir}}打包 ZIP{{else}}下载{{end}}
                            </a>
                        </div>
                    </article>
                    {{end}}
                </div>

                <div class="empty-state" data-empty-state>没有匹配的文件或目录</div>
            </section>
        </section>
    </main>

    {{if .upload}}
    <dialog class="upload-dialog" id="uploadDialog" aria-labelledby="uploadTitle">
        <header>
            <h2 id="uploadTitle">上传文件</h2>
            <button class="upload-close" type="button" data-close-upload aria-label="关闭上传">×</button>
        </header>
        <p class="upload-note">上传到当前目录，文件会保存到 <b>{{- .pathTitle -}}</b>。</p>
        <form class="upload-form" action="/file/upload" method="post" enctype="multipart/form-data" data-upload-form>
            <input type="hidden" name="path" value="{{- .pathTitle -}}">
            <input class="file-input" id="uploadFile" type="file" name="upload_file">
            <div class="upload-pick">
                <svg class="icon"><use href="#i-up"></use></svg>
                <span class="file-picker-name" data-file-name>未选择文件</span>
                <label class="button" for="uploadFile" data-upload-choose>选择文件</label>
            </div>
            <label class="upload-basic"><input type="checkbox" data-basic-upload> 普通上传（不续传，允许覆盖同名文件）</label>
            <div class="upload-feedback" data-upload-feedback hidden>
                <div class="upload-status-line" data-upload-status-line>
                    <span data-upload-status role="status" aria-live="polite">准备上传</span>
                    <span class="upload-percent" data-upload-percent>0%</span>
                </div>
                <div class="upload-progress" data-upload-progress aria-hidden="true">
                    <span class="upload-progress-bar" data-upload-progress-bar></span>
                </div>
            </div>
            <div class="upload-actions">
                <button class="button" type="button" data-close-upload>取消</button>
                <button class="button primary" type="submit" data-upload-submit disabled>上传</button>
            </div>
        </form>
    </dialog>
    {{end}}

    {{if .upload}}<script src="/assets/sha256.min.js"></script><script src="/assets/resume.js"></script>{{end}}
    <script>
        (function () {
            var shell = document.getElementById("fileBrowser");
            var search = document.getElementById("fileSearch");
            var visibleCount = document.querySelector("[data-visible-count]");
            var totalCount = document.querySelector("[data-total-count]");
            var list = document.querySelector("[data-file-list]");
            var fileInput = document.getElementById("uploadFile");
            var fileName = document.querySelector("[data-file-name]");
            var uploadForm = document.querySelector("[data-upload-form]");
            var uploadChoose = document.querySelector("[data-upload-choose]");
            var uploadSubmit = document.querySelector("[data-upload-submit]");
            var uploadFeedback = document.querySelector("[data-upload-feedback]");
            var uploadStatusLine = document.querySelector("[data-upload-status-line]");
            var uploadStatus = document.querySelector("[data-upload-status]");
            var uploadPercent = document.querySelector("[data-upload-percent]");
            var uploadProgressBar = document.querySelector("[data-upload-progress-bar]");
            var viewButtons = Array.prototype.slice.call(document.querySelectorAll("[data-view-toggle]"));

            function setView(view) {
                var isGrid = view === "grid";
                shell.classList.toggle("view-grid", isGrid);
                shell.classList.toggle("view-list", !isGrid);
                viewButtons.forEach(function (button) {
                    var active = button.getAttribute("data-view-toggle") === view;
                    button.classList.toggle("is-active", active);
                    button.setAttribute("aria-pressed", active ? "true" : "false");
                });
                try {
                    window.localStorage.setItem("onetiny.fileView", view);
                } catch (error) {
                    return;
                }
            }

            function filterEntries() {
                var query = search ? search.value.trim().toLowerCase() : "";
                var entries = Array.prototype.slice.call(document.querySelectorAll("[data-file-entry]"));
                var names = {};
                var allNames = {};

                entries.forEach(function (entry) {
                    var text = (entry.getAttribute("data-search-text") || "").toLowerCase();
                    var visible = query === "" || text.indexOf(query) !== -1;
                    entry.hidden = !visible;
                    if (entry.hasAttribute("data-countable")) {
                        allNames[text] = true;
                    }
                    if (visible && entry.hasAttribute("data-countable")) {
                        names[text] = true;
                    }
                });

                var total = Object.keys(names).length;
                if (visibleCount) {
                    visibleCount.textContent = String(total);
                }
                if (list) {
                    list.classList.toggle("has-no-results", total === 0);
                }
                if (totalCount) {
                    totalCount.textContent = String(Object.keys(allNames).length);
                }
            }

            function hasSelectedUploadFile() {
                return Boolean(fileInput && fileInput.files && fileInput.files.length > 0);
            }

            function setUploadBusy(isBusy) {
                if (fileInput) {
                    fileInput.disabled = isBusy;
                }
                if (uploadChoose) {
                    uploadChoose.classList.toggle("is-disabled", isBusy);
                }
                if (uploadSubmit) {
                    uploadSubmit.disabled = isBusy || !hasSelectedUploadFile();
                }
            }

            function setUploadProgress(percent, message, state) {
                var safePercent = Math.max(0, Math.min(100, percent));
                if (uploadFeedback) {
                    uploadFeedback.hidden = false;
                }
                if (uploadStatus) {
                    uploadStatus.textContent = message;
                }
                if (uploadPercent) {
                    uploadPercent.textContent = String(Math.round(safePercent)) + "%";
                }
                if (uploadProgressBar) {
                    uploadProgressBar.style.width = String(safePercent) + "%";
                }
                if (uploadStatusLine) {
                    uploadStatusLine.classList.toggle("is-success", state === "success");
                    uploadStatusLine.classList.toggle("is-error", state === "error");
                }
            }

            function uploadFailureText(xhr) {
                var text = "";
                try {
                    text = String(xhr.responseText || "").trim();
                } catch (error) {
                    text = "";
                }
                if (text && text.length <= 120 && text.indexOf("<") === -1) {
                    return text;
                }
                if (xhr.status === 413) {
                    return "文件或请求超过服务器上限，请选择更小的文件。";
                }
                return "上传失败，请检查网络后重试。";
            }

            function hideUploadProgress() {
                if (uploadStatus) {
                    uploadStatus.textContent = "准备上传";
                }
                if (uploadPercent) {
                    uploadPercent.textContent = "0%";
                }
                if (uploadProgressBar) {
                    uploadProgressBar.style.width = "0%";
                }
                if (uploadStatusLine) {
                    uploadStatusLine.classList.remove("is-success", "is-error");
                }
                if (uploadFeedback) {
                    uploadFeedback.hidden = true;
                }
            }

            document.addEventListener("click", function (event) {
                var download = event.target.closest("[data-download-link]");
                if (download) {
                    event.stopPropagation();
                    return;
                }

                var entry = event.target.closest("[data-open-url]");
                if (!entry) {
                    return;
                }
                window.location.href = entry.getAttribute("data-open-url");
            });

            document.addEventListener("keydown", function (event) {
                if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
                    event.preventDefault();
                    if (search) {
                        search.focus();
                        search.select();
                    }
                    return;
                }

                if (event.key !== "Enter") {
                    return;
                }
                var entry = event.target.closest("[data-open-url]");
                if (!entry) {
                    return;
                }
                window.location.href = entry.getAttribute("data-open-url");
            });

            viewButtons.forEach(function (button) {
                button.addEventListener("click", function () {
                    setView(button.getAttribute("data-view-toggle"));
                });
            });

            if (search) {
                search.addEventListener("input", filterEntries);
            }

            if (fileInput && fileName) {
                fileInput.addEventListener("change", function () {
                    var hasFile = hasSelectedUploadFile();
                    fileName.textContent = hasFile ? fileInput.files[0].name : "未选择文件";
                    if (uploadSubmit) {
                        uploadSubmit.disabled = !hasFile;
                    }
                    hideUploadProgress();
                });
            }

            if (uploadForm) {
                uploadForm.addEventListener("submit", function (event) {
                    if (!hasSelectedUploadFile()) {
                        event.preventDefault();
                        return;
                    }

                    var basic = uploadForm.querySelector('[data-basic-upload]').checked;
                    if (!basic && window.oneTinyResume && window.sha256 && window.fetch && Blob.prototype.arrayBuffer) {
                        event.preventDefault();
                        var file = fileInput.files[0];
                        var dir = uploadForm.elements.path.value;
                        var confirmed = 0;
                        setUploadBusy(true);
                        setUploadProgress(0, '正在识别文件...', '');
                        window.oneTinyResume.upload(file, dir, function (percent, text) {
                            confirmed = percent;
                            setUploadProgress(percent, text, '');
                        }).then(function () {
                            setUploadProgress(100, '上传成功', 'success');
                            window.location.reload();
                        }).catch(function (err) {
                            setUploadBusy(false);
                            setUploadProgress(confirmed, (err.status ? err.message : '未完成，请检查网络或登录状态') + '；再点上传可重试。', 'error');
                        });
                        return;
                    }
                    if (!basic) {
                        event.preventDefault();
                        setUploadProgress(0, '此浏览器不支持续传；如需从头上传，请先勾选普通上传。', 'error');
                        return;
                    }
                    if (!window.FormData || !window.XMLHttpRequest) {
                        return;
                    }

                    event.preventDefault();

                    var formData = new FormData(uploadForm);
                    var xhr = new XMLHttpRequest();
                    setUploadBusy(true);
                    setUploadProgress(0, "正在准备上传...", "");

                    if (xhr.upload) {
                        xhr.upload.addEventListener("progress", function (progressEvent) {
                            if (!progressEvent.lengthComputable || progressEvent.total <= 0) {
                                setUploadProgress(8, "正在上传...", "");
                                return;
                            }
                            setUploadProgress((progressEvent.loaded / progressEvent.total) * 100, "正在上传...", "");
                        });
                    }

                    xhr.addEventListener("load", function () {
                        if (xhr.status >= 200 && xhr.status < 400) {
                            setUploadProgress(100, "上传成功，正在刷新列表...", "success");
                            window.setTimeout(function () { window.location.reload(); }, 700);
                            return;
                        }
                        setUploadBusy(false);
                        if (xhr.status === 401) {
                            setUploadProgress(0, "登录状态已失效，请刷新页面重新登录。", "error");
                            return;
                        }
                        setUploadProgress(0, uploadFailureText(xhr), "error");
                    });

                    xhr.addEventListener("error", function () {
                        setUploadBusy(false);
                        setUploadProgress(0, "上传失败，请检查网络后重试。", "error");
                    });

                    xhr.addEventListener("abort", function () {
                        setUploadBusy(false);
                        setUploadProgress(0, "上传已取消。", "error");
                    });

                    xhr.open("POST", uploadForm.getAttribute("action") || "/file/upload");
                    xhr.send(formData);
                });
            }

            try {
                setView(window.localStorage.getItem("onetiny.fileView") || "list");
            } catch (error) {
                setView("list");
            }
            filterEntries();
        })();

        (function () {
            var dialog = document.getElementById("uploadDialog");
            var open = document.getElementById("openUpload");
            if (!dialog || !open) {
                return;
            }
            open.addEventListener("click", function () { dialog.showModal(); });
            Array.prototype.forEach.call(document.querySelectorAll("[data-close-upload]"), function (button) {
                button.addEventListener("click", function () { dialog.close(); });
            });
        })();
    </script>
</body>

</html>
