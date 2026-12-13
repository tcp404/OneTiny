/* OneTiny resumable upload, for ordinary HTTP LAN origins (no Web Crypto required). */
(function (global) {
    'use strict';
    const endpoint = '/upload-session';
    const block = 4 * 1024 * 1024;
    const memory = new Map();
    function remember(key, value) {
        if (value) memory.set(key, value); else memory.delete(key);
        try { if (value) localStorage.setItem(key, value); else localStorage.removeItem(key); } catch (_) { /* Same-tab retry still works. */ }
    }
    function recall(key) {
        try { return memory.get(key) || localStorage.getItem(key); } catch (_) { return memory.get(key); }
    }
    async function request(url, method, headers, body) {
        const r = await fetch(url, {method, headers, body, credentials: 'same-origin', redirect: 'error', cache: 'no-store'});
        if (!r.ok) {
            const message = ({401:'登录状态已失效，请刷新页面重新登录',403:'上传权限或共享目录已改变',409:'上传位置冲突或已有同名文件',413:'分块太大',422:'文件内容校验失败',503:'上传会话配额已满',507:'目标磁盘无法保存，请尝试普通上传'})[r.status];
            const err = new Error(message || ('上传失败（HTTP ' + r.status + '）')); err.status = r.status; throw err;
        }
        return r;
    }
    async function upload(file, dir, progress) {
        const hash = global.sha256.create();
        for (let i=0; i<file.size; i+=block) {
            hash.update(await file.slice(i,i+block).arrayBuffer());
            progress(0, '正在识别文件 ' + Math.min(100, Math.round((i+block)/file.size*100)) + '%');
        }
        const digest = hash.hex();
        const key = 'onetiny.upload.' + JSON.stringify([dir,file.name,file.size,digest]);
        let id = recall(key), offset = 0;
        if (id) {
            try {
                const r = await request(endpoint,'HEAD',{'Upload-Token':id});
                if (r.headers.get('Upload-Complete') === 'true') { remember(key,null); return; }
                offset = Number(r.headers.get('Upload-Offset'));
                if (!Number.isSafeInteger(offset) || offset<0 || offset>file.size) throw new Error('服务器返回的续传位置无效');
            } catch (err) { if (err.status!==404) throw err; remember(key,null); id=null; }
        }
        if (!id) {
            const r = await request(endpoint,'POST',{'Content-Type':'application/json'},JSON.stringify({name:file.name,dir,size:file.size,digest}));
            id = (await r.json()).id; remember(key,id);
        }
        const headers = {'Upload-Token':id};
        while (offset < file.size) {
            const end = Math.min(file.size,offset+block);
            progress(offset/file.size*100,'正在上传，已确认 ' + Math.floor(offset/file.size*100) + '%');
            const r = await request(endpoint,'PATCH',{...headers,'Upload-Offset':String(offset)},file.slice(offset,end));
            if (Number(r.headers.get('Upload-Offset')) !== end) throw new Error('分块未获确认，请重试');
            offset = end;
        }
        await request(endpoint+'/finish','POST',headers); remember(key,null);
    }
    global.oneTinyResume = {upload};
})(window);
