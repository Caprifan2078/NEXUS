import http.client
import json
import threading
import unittest

import local_planner_workspace as w
import ollama_plan as p

class WorkspaceTests(unittest.TestCase):
    def setUp(self):
        self.calls=[]
        self.plan={"schema":p.SCHEMA,"steps":[{"tool":"duplicates"}]}
        def generate(task,model,**kw):
            self.calls.append((task,model,kw))
            if task=="unsupported":
                raise p.UnsupportedTask("empty")
            if task=="invalid":
                return {"schema":p.SCHEMA,"steps":[{"tool":"shell"}]}
            return self.plan
        self.server=w.WorkspaceServer("mock:local",generate=generate)
        self.thread=threading.Thread(target=self.server.serve_forever,kwargs={"poll_interval":0.01},daemon=True)
        self.thread.start()
        self.addCleanup(self.cleanup)

    def cleanup(self):
        self.server.shutdown()
        self.server.server_close()
        self.thread.join(timeout=2)

    def request(self,method,path,body=None,headers=None):
        c=http.client.HTTPConnection("127.0.0.1",self.server.server_port,timeout=3)
        try:
            c.request(method,path,body,headers or {})
            r=c.getresponse()
            return r.status,dict(r.getheaders()),r.read()
        finally:
            c.close()

    def post(self,body=None,**overrides):
        headers={"Origin":self.server.origin,"X-Nexus-Session":self.server.token,"Content-Type":"application/json"}
        headers.update(overrides)
        return self.request("POST",self.server.page_path+"plan",body or b'{"task":"find duplicates"}',headers)

    def test_workspace_capability_and_offline_separation(self):
        status,headers,html=self.request("GET",self.server.page_path)
        self.assertEqual(status,200)
        self.assertEqual(headers["Cache-Control"],"no-store")
        self.assertEqual(headers["X-Frame-Options"],"DENY")
        self.assertEqual(headers["Referrer-Policy"],"no-referrer")
        self.assertIn(b"localPlannerGenerate",html)
        self.assertIn(b"connect-src 'self'",html)
        self.assertIn(self.server.token.encode(),html)
        original=w.bundle()
        self.assertIn("connect-src 'none'",original)
        self.assertNotIn("localPlannerGenerate",original)
        for path in ("/","/session/wrong/","/scripts/ollama_plan.py","/../README.md"):
            self.assertEqual(self.request("GET",path)[0],404)
        self.assertEqual(self.request("GET",self.server.page_path,headers={"Host":"example.invalid"})[0],404)

    def test_explicit_request_and_plan_validation(self):
        status,headers,data=self.post()
        self.assertEqual(status,200)
        self.assertEqual(json.loads(data),{"plan":self.plan})
        self.assertEqual(self.calls,[("find duplicates","mock:local",{"port":11434,"timeout":120})])
        self.assertNotIn("Access-Control-Allow-Origin",headers)
        self.assertEqual(self.post(b'{"task":"unsupported"}')[0],422)
        self.assertEqual(self.post(b'{"task":"invalid"}')[0],502)

    def test_reject_cross_origin_and_invalid_requests_before_generation(self):
        for headers,status in [
            ({"Origin":"https://example.invalid"},403),
            ({"Origin":"null"},403),
            ({"Origin":""},403),
            ({"X-Nexus-Session":"wrong"},403),
            ({"Host":"example.invalid"},404),
            ({"Content-Type":"text/plain"},415),
            ({"Transfer-Encoding":"chunked"},415),
        ]:
            with self.subTest(headers=headers):
                self.assertEqual(self.post(**headers)[0],status)
        for body,status in [
            (b'{"task":"x","file":"secret.txt"}',400),
            (b'{"task":"x","task":"y"}',400),
            (b'{"task":null}',400),
            (b'{"task":" "}',400),
            (b'{"task":"\\u0000"}',400),
            (b'{"task":"\\ud800"}',400),
            (b'x'*(w.MAX_BODY+1),413),
        ]:
            self.assertEqual(self.post(body)[0],status)
        self.assertEqual(self.calls,[])

    def test_model_discovery_and_selection(self):
        self.server.discover = lambda **kw: [{"name":"other:local"},{"name":"mock:local"}]
        headers={"Origin":self.server.origin,"X-Nexus-Session":self.server.token,"Content-Type":"application/json"}
        status,_,data=self.request("POST",self.server.page_path+"models",b"{}",headers)
        self.assertEqual(status,200)
        self.assertEqual(json.loads(data),{"models":["other:local","mock:local"],"preferred":"mock:local"})
        self.assertEqual(self.calls,[])
        self.assertEqual(self.post(b'{"task":"find","model":"other:local"}')[0],200)
        self.assertEqual(self.calls[-1][1],"other:local")
        self.assertEqual(self.post(b'{"task":"find","model":"x-cloud"}')[0],400)
        self.assertEqual(self.request("POST",self.server.page_path+"models",b'{"url":"http://example.invalid"}',headers)[0],400)
        def unavailable(**kw):
            raise p.PlanError("offline")
        self.server.discover=unavailable
        self.assertEqual(self.request("POST",self.server.page_path+"models",b"{}",headers)[0],503)
        self.server.inference_slot.acquire()
        try:
            self.assertEqual(self.request("POST",self.server.page_path+"models",b"{}",headers)[0],429)
        finally:
            self.server.inference_slot.release()

    def test_busy_rejects_without_queueing(self):
        self.server.inference_slot.acquire()
        try:
            self.assertEqual(self.post()[0],429)
            self.assertEqual(self.calls,[])
        finally:
            self.server.inference_slot.release()
        self.assertEqual(self.post()[0],200)

if __name__=="__main__":
    unittest.main()
