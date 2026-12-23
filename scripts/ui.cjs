// Short-lived loopback relay to a network-isolated Docker lab. Only GET, no write endpoints.
const {spawn}=require('node:child_process')
const http=require('node:http')
const id=process.env.SENTINEL_UI_CONTAINER
if(!/^[a-f0-9]{64}$/.test(id))throw Error('invalid lab ID')
const server=http.createServer((req,res)=>{
 const valid=['/','/v1/events','/v1/agents','/v1/incidents','/v1/history','/v1/policy','/v1/stream']
 if(req.method!=='GET'||!valid.includes(req.url)||req.headers.host!==server.address().address+':'+server.address().port){res.writeHead(404).end();return}
 if(req.url!=='/'&&req.headers.authorization!=='Bearer '+process.env.READ_TOKEN){res.writeHead(403).end();return}
 res.setHeader('Content-Type',req.url==='/'?'text/html; charset=utf-8':req.url.endsWith('stream')?'text/event-stream':'application/json')
 const curl=spawn('docker',['exec','-i',id,'curl','-fsSN','-H','@-','http://127.0.0.1:8080'+req.url])
 curl.stdin.end('Authorization: Bearer '+process.env.READ_TOKEN+'\n')
 curl.stderr.pipe(process.stderr);curl.stdout.pipe(res);res.on('close',()=>curl.kill())
})
server.listen(0,'127.0.0.1',()=>{
 process.env.SENTINEL_URL='http://127.0.0.1:'+server.address().port
 const child=spawn(process.execPath,['scripts/browser.cjs'],{stdio:'inherit'})
 child.on('exit',code=>{process.exitCode=code??1;server.close();server.closeAllConnections()})
})
