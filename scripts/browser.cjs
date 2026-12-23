const { chromium }=require('playwright-core')
const {pathToFileURL}=require('node:url')
const assert=require('node:assert/strict')
;(async()=>{
 const browser=await chromium.launch({channel:process.env.CHANNEL||'msedge'})
 try{
 const p=await browser.newPage()
 p.setDefaultTimeout(15000)
 const errors=[]
 p.on('pageerror',e=>errors.push(e.message))
 const online=!!process.env.SENTINEL_URL
 if(online){
 p.on('pageerror',err=>console.error(err.message))
 p.on('response',r=>console.log(r.status(),new URL(r.url()).pathname))
 await p.goto(process.env.SENTINEL_URL)
 await p.fill('#token',process.env.READ_TOKEN)
 await p.check('#live')
 await p.click('button')
 await p.waitForSelector('#health article').catch(async e=>{console.error(await p.locator('#statusLine').textContent());throw e})
 await p.waitForFunction(()=>document.querySelector('#statusLine').textContent.startsWith('Connected'))
 }else{
 await p.goto(pathToFileURL(process.cwd()+'/public-demo/index.html').href)
 assert.equal(await p.locator('form,button,textarea').count(),0)
 assert.equal(await p.locator('#mode').innerText(),'Recorded Interactive Demonstration')
 }
 if(online){
 await p.waitForFunction(()=>document.querySelector('main').textContent.includes('OPEN'))
 const first=await p.locator('main').innerText()
 await p.waitForFunction(x=>document.querySelector('main').innerText!==x,first)
 }
 await p.locator('summary').first().click()
 const timeline=await p.locator('main details').first().innerText()
 assert.match(timeline,/ns/)
 if(online){
   const health=await p.locator('#health').innerText()
   assert.match(health,/durable.*buffered.*retries.*DB connected/)
   console.log(health)
 }
 await p.screenshot({path:'evidence/p3/'+(online?'verified-live':'verified-offline')+'.png',fullPage:!online})
 await p.fill('#search',online?'open_write':'fork')
 assert.ok(await p.locator('details').count()>=2)
 const event=p.locator('main details').filter({hasText:online?'OPEN_WRITE':'FORK'}).last()
 await event.locator('summary').click()
 const evidence=await event.innerText()
 assert.match(evidence,/Process lineage/)
 assert.match(evidence,/→/)
 if(online) assert.ok(evidence.includes(process.env.SENTINEL_UI_CONTAINER))
 console.log('timeline, lineage and workload context checked')
 await p.fill('#search','no-such-lab-event')
 await p.getByText('No matching evidence').waitFor()
 assert.deepEqual(errors,[])
 console.log(online?'live':'offline','investigation, filter, empty state passed')
 }finally{await browser.close()}
})().catch(err=>{console.error(err);process.exitCode=1})
