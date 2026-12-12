import assert from 'node:assert/strict';
import vm from 'node:vm';
const origin=process.argv[2];
const storage=new Map();
const scripts=await Promise.all(['sha256.min.js','resume.js'].map(async n => {const r=await fetch(origin+'/assets/'+n); assert.equal(r.status,200);return r.text();}));
const offsets=[];
let dropChunk=true, dropFinish=true;
async function transport(path, options) {
    const r=await fetch(origin+path,options);
    if(options.method==='PATCH') { offsets.push(Number(options.headers['Upload-Offset']));assert.equal(r.status,204);if(dropChunk){dropChunk=false;throw Error('lost chunk acknowledgement');} }
    if(path.endsWith('/finish')&&dropFinish){assert.equal(r.status,204);dropFinish=false;throw Error('lost completion acknowledgement');}
    return r;
}
function reload(send=transport) {
    const env={fetch:send,ArrayBuffer,Uint8Array,localStorage:{getItem:k=>storage.get(k),setItem:(k,v)=>storage.set(k,v),removeItem:k=>storage.delete(k)}};
    env.window=env;const ctx=vm.createContext(env);scripts.forEach(s=>vm.runInContext(s,ctx));return env.oneTinyResume;
}
const block=4*1024*1024;
const makeFile=(last)=>Object.assign(new Blob([new Uint8Array(block),last]),{name:'browser-upload.bin'});
await assert.rejects(reload().upload(makeFile('tail'),'/',()=>{}),/lost chunk/);
const wrong=makeFile('xxxx');
// Re-selecting a same-name/size but different file must not append to the old session.
// Stop the independent session before its first chunk reaches the server.
const captured=[];
const previousSize=storage.size;
const alternateFetch=async (path,options)=>{captured.push(options.method);if(options.method==='PATCH') throw Error('stop alternate file');return transport(path,options);};
await assert.rejects(reload(alternateFetch).upload(wrong,'/',()=>{}),/stop alternate file/);
assert.deepEqual(captured,['POST','PATCH']);assert.equal(storage.size,previousSize+1);
const second=reload();
// Continue the original first: a lost final response must not cause re-publication.
await assert.rejects(second.upload(makeFile('tail'),'/',()=>{}),/lost completion/);
await reload().upload(makeFile('tail'),'/',()=>{});
assert.deepEqual(offsets,[0,block]);
await assert.rejects(reload().upload(wrong,'/',()=>{}),e=>e.status===409);
assert.equal(storage.size,1); // Only the deliberately abandoned alternate session remains.
