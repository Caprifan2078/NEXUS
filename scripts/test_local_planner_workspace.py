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

    def test_inference_slot_released_before_response(self):
        # Covers all three acquisition sites and both successful and
        # rejected inference results. A response must never be published
        # while the finished request still owns the inference slot.
        from unittest.mock import patch
        original = w.WorkspaceHandler.reply
        observed = []
        server = self.server
        def checked_reply(handler, status, data, *args, **kwargs):
            free = server.inference_slot.acquire(blocking=False)
            if free:
                server.inference_slot.release()
            observed.append((status, free))
            return original(handler, status, data, *args, **kwargs)
        server.discover = lambda **kw: [{"name":"mock:local"}]
        server.diagnose = lambda **kw: {"models":[{"name":"mock:local"}]}
        server.chat = lambda *a, **kw: {"text":"Ответ", "truncated":False}
        server.benchmark = lambda *a, **kw: {"model":"mock:local","tokensPerSecond":10}
        server.pull = lambda *a, **kw: None
        headers = {"Origin":server.origin,"X-Nexus-Session":server.token,"Content-Type":"application/json"}
        def send(route, obj):
            return self.request("POST",server.page_path+route,json.dumps(obj).encode("utf-8"),headers)[0]
        def unavailable(*a, **kw):
            raise OSError("fixture failure")
        with patch.object(w.WorkspaceHandler,"reply",checked_reply):
            self.assertEqual(self.post()[0],200)
            self.assertEqual(self.post(b'{"task":"unsupported"}')[0],422)
            self.assertEqual(self.post(b'{"task":"invalid"}')[0],502)
            self.assertEqual(send("models",{}),200)
            self.assertEqual(send("diagnostics",{}),200)
            self.assertEqual(send("chat",{"model":"mock:local","messages":[{"role":"user","content":"hi"}]}),200)
            self.assertEqual(send("benchmark",{"model":"mock:local"}),200)
            self.assertEqual(send("pull",{"model":next(iter(p.PULL_CATALOG))}),200)
            server.discover = server.diagnose = server.chat = server.benchmark = server.pull = unavailable
            self.assertEqual(send("models",{}),503)
            self.assertEqual(send("diagnostics",{}),503)
            self.assertEqual(send("chat",{"model":"mock:local","messages":[{"role":"user","content":"hi"}]}),502)
            self.assertEqual(send("benchmark",{"model":"mock:local"}),502)
            self.assertEqual(send("pull",{"model":next(iter(p.PULL_CATALOG))}),502)
        self.assertEqual(len(observed),13)
        self.assertTrue(all(free for _,free in observed),observed)

    def test_sequential_request_during_previous_response_cleanup(self):
        # Hold the first handler after its body is sent. The next client
        # request must succeed even though the previous thread has not exited.
        from unittest.mock import patch
        original = w.WorkspaceHandler.reply
        sent = threading.Event()
        finish = threading.Event()
        calls = []
        def delayed_reply(handler,status,data,*args,**kwargs):
            first = not calls
            calls.append(status)
            original(handler,status,data,*args,**kwargs)
            if first:
                sent.set()
                finish.wait(3)
        with patch.object(w.WorkspaceHandler,"reply",delayed_reply):
            try:
                self.assertEqual(self.post()[0],200)
                self.assertTrue(sent.wait(1))
                self.assertEqual(self.post()[0],200)
            finally:
                finish.set()
        self.assertEqual(calls,[200,200])

    def test_chat_upstream_status_and_recovery(self):
        from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
        status = 200
        class Engine(BaseHTTPRequestHandler):
            def log_message(self, *_):
                pass
            def do_GET(self):
                payload = b'{"models":[{"name":"mock:local"}]}'
                self.send_response(200)
                self.send_header("Content-Length", str(len(payload)))
                self.end_headers()
                self.wfile.write(payload)
            def do_POST(self):
                self.rfile.read(int(self.headers["Content-Length"]))
                if status != 200:
                    self.send_error(status, "private upstream diagnostic")
                    return
                payload = b'{"done":true,"done_reason":"stop","message":{"role":"assistant","content":"ok"}}'
                self.send_response(200)
                self.send_header("Content-Length",str(len(payload)))
                self.end_headers()
                self.wfile.write(payload)
        with ThreadingHTTPServer(("127.0.0.1",0),Engine) as engine:
            thread = threading.Thread(target=engine.serve_forever, kwargs={"poll_interval":0.01}, daemon=True)
            thread.start()
            self.server.ollama_port = engine.server_port
            headers={"Origin":self.server.origin,"X-Nexus-Session":self.server.token,"Content-Type":"application/json"}
            body=b'{"model":"mock:local","messages":[{"role":"user","content":"private draft"}]}'
            try:
                for status,want,hint in [(400,502,"отклонил запрос"),(408,504,"не успела"),(413,413,"размер запроса"),(429,429,"занят"),(503,503,"временно недоступен"),(504,504,"не успела"),(500,502,"Не удалось")]:
                    code,_,data=self.request("POST",self.server.page_path+"chat",body,headers)
                    self.assertEqual(code,want)
                    self.assertIn(hint,json.loads(data)["error"])
                    self.assertNotIn(b"private",data)
                    self.assertTrue(self.server.inference_slot.acquire(blocking=False))
                    self.server.inference_slot.release()
                status=200
                code,_,data=self.request("POST",self.server.page_path+"chat",body,headers)
                self.assertEqual(code,200)
                self.assertEqual(json.loads(data),{"text":"ok","truncated":False})
            finally:
                engine.shutdown()
                thread.join(timeout=2)

    def test_chat_timeout_classification(self):
        for exc in (TimeoutError("private"),p.EngineTimeout("private")):
            code,message=p.chat_failure(exc)
            self.assertEqual(code,504)
            self.assertIn("не успела",message)
            self.assertNotIn("private",message)

    def test_chat_optional_phase_telemetry(self):
        headers={"Origin":self.server.origin,"X-Nexus-Session":self.server.token,"Content-Type":"application/json"}
        body=b'{"model":"mock:local","messages":[{"role":"user","content":"fixture"}]}'
        base={"text":"ok","truncated":False}
        valid={"promptTokens":42,"outputTokens":9,"promptMs":1250.0,"generationMs":40.0}
        for metrics,expected in [(valid,{**base,"metrics":valid}),
            (None,base), ([],base), ({**valid,"promptTokens":True},base),
            ({**valid,"outputTokens":0},base), ({**valid,"promptMs":float("nan")},base),
            ({**valid,"generationMs":float("inf")},base), ({**valid,"promptMs":-1},base),
            ({**valid,"outputTokens":1048577},base), ({**valid,"secret":"private"},base)]:
            with self.subTest(metrics=metrics):
                self.server.chat=lambda *a, **kw: {**base,"metrics":metrics}
                code,_,data=self.request("POST",self.server.page_path+"chat",body,headers)
                self.assertEqual(code,200)
                self.assertEqual(json.loads(data),expected)
        self.server.chat=lambda *a,**kw:{**base,"unexpected":"private"}
        self.assertEqual(self.request("POST",self.server.page_path+"chat",body,headers)[0],502)


if __name__=="__main__":
    unittest.main()
