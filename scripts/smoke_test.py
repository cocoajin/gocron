#!/usr/bin/env python3
"""使用临时 SQLite 数据和本地回环端口测试调度器与执行节点。"""
from datetime import datetime
import json
import os
import pathlib
import re
import socket
import sqlite3
import subprocess
import tempfile
import time
import urllib.parse
import urllib.request

ROOT = pathlib.Path(__file__).resolve().parents[1]


def port():
    with socket.socket() as sock:
        sock.bind(('127.0.0.1', 0))
        return sock.getsockname()[1]


def wait_for(check, message, timeout=10):
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        result = check()
        if result:
            return result
        time.sleep(.05)
    raise AssertionError(message)


def stop(process):
    if process.poll() is None:
        process.terminate()
        try:
            process.wait(timeout=15)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait()
            raise


def exited(pid):
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return True
    return False


with tempfile.TemporaryDirectory(prefix='gocron-smoke-') as directory:
    data_dir = pathlib.Path(directory)
    webport, nodeport = port(), port()
    while nodeport == webport:
        nodeport = port()
    base = f'http://127.0.0.1:{webport}'
    env = dict(os.environ, GOCRON_DATA_DIR=directory)
    http = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    token = ''

    def api(path, data=None, *, expected=0, auth=None):
        body = None if data is None else urllib.parse.urlencode(data).encode()
        req = urllib.request.Request(base + '/api' + path, data=body)
        credential = token if auth is None else auth
        if credential:
            req.add_header('Auth-Token', credential)
        with http.open(req, timeout=10) as response:
            result = json.load(response)
        # 失败时只输出接口与错误码，避免将登录令牌写到测试日志中。
        assert result['code'] == expected, (path, expected, result['code'])
        return result['data']

    def login(name, password, expected=0):
        return api('/user/login', dict(username=name, password=password), expected=expected, auth='')

    def check_overview(total, enabled, logs=(), *, auth=None):
        summary = api('/task/overview', auth=auth)
        assert summary['total'] == total and summary['enabled'] == enabled
        assert summary['paused'] == total - enabled
        # 用服务端日期核对计数，允许用例跨越午夜。
        now = datetime.fromisoformat(summary['now'].replace('Z', '+00:00'))
        today = [log for log in logs if datetime.fromisoformat(
            log['start_time'].replace('Z', '+00:00')).astimezone(now.tzinfo).date() == now.date()]
        assert summary['today'] == len(today)
        assert summary['failures'] == sum(log['status'] == 0 for log in today)

    def check_last_runs(logs):
        for task in api('/task')['data']:
            latest = next(log for log in logs if log['task_id'] == task['id'])
            assert task['last_run'] == dict(time=latest['start_time'], status=latest['status'])

    def start_web():
        process = subprocess.Popen(
            [str(ROOT / 'bin/gocron'), 'web', '--host', '127.0.0.1', '-p', str(webport)],
            cwd=directory, env=env, stdout=output, stderr=output)

        def ready():
            if process.poll() is not None:
                raise RuntimeError('scheduler failed to start')
            try:
                api('/install/status', auth='')
                return True
            except OSError:
                return False

        try:
            wait_for(ready, 'scheduler startup timed out')
            return process
        except BaseException:
            stop(process)
            raise

    def node_ready():
        if node.poll() is not None:
            raise RuntimeError('node failed to start')
        try:
            with socket.create_connection(('127.0.0.1', nodeport), timeout=.1):
                return True
        except OSError:
            return False

    with (data_dir / 'smoke.log').open('w+') as output:
        node = subprocess.Popen(
            [str(ROOT / 'bin/gocron-node'), '-s', f'127.0.0.1:{nodeport}'],
            cwd=directory, env=env, stdout=output, stderr=output)
        web = None
        try:
            wait_for(node_ready, 'node startup timed out')
            web = start_web()
            # 首页及其依赖的脚本、样式均应由打包后的二进制文件提供。
            with http.open(base + '/', timeout=10) as response:
                assets = re.findall(r'(?:src|href)="(/public/[^"]+)"', response.read().decode())
            for extension in ('.js', '.css'):
                assert any(asset.endswith(extension) for asset in assets), extension
            for asset in assets:
                with http.open(base + asset, timeout=10) as response:
                    assert response.read(1), asset

            assert api('/install/status') is False
            admin = dict(admin_username='tester', admin_password='x')
            api('/install/store', dict(admin, admin_username='   '), expected=1)
            api('/install/store', dict(admin, admin_password=''), expected=1)
            # 安装标记丢失时也不应覆盖已有的配置和认证密钥。
            config_path = data_dir / 'conf/app.ini'
            config_path.write_text('existing-config')
            api('/install/store', admin, expected=1)
            assert config_path.read_text() == 'existing-config'
            config_path.unlink()
            # 模拟版本文件无法写入，验证数据表回滚后仍能重新安装。
            version_path = data_dir / 'conf/.version'
            version_path.mkdir()
            api('/install/store', admin, expected=1)
            assert not config_path.exists() and not (data_dir / 'conf/install.lock').exists()
            assert api('/install/status') is False
            version_path.rmdir()
            session = api('/install/store', admin)
            assert session['username'] == 'tester' and session['is_admin'] == 1 and session['uid'] > 0
            assert session['token'] and api('/install/status') is True
            api('/task', expected=401)
            api('/task/overview', expected=401)
            # 首次安装返回的会话即可访问任务，无需重复登录。
            token = session['token']
            check_overview(0, 0)
            api('/install/store', admin, expected=1)
            for action in ('disable', 'remove'):
                api(f"/user/{action}/{session['uid']}", {}, expected=1)

            preview = api('/task/preview', dict(spec='@every 5m'))
            times = [datetime.fromisoformat(t.replace('Z', '+00:00')) for t in preview['times']]
            assert not preview['error'] and preview['timezone'] and len(times) == 3
            assert all((b - a).total_seconds() == 300 for a, b in zip(times, times[1:]))
            for invalid in ('*/0 * * * * *', '0 0 0 31 2 *'):
                preview = api('/task/preview', dict(spec=invalid))
                assert preview['error'] and not preview['times']
            api('/host/store', dict(name='127.0.0.1', alias='Local smoke node', port=nodeport))
            hid = api('/host')['data'][0]['id']
            api(f'/host/ping/{hid}')
            common = dict(level=1, spec='0 0 0 1 1 *', http_method=1, timeout=5, multi=2,
                          retry_times=0, retry_interval=0, notify_status=1, notify_type=1,
                          dependency_status=1)
            shell = dict(common, name='Shell smoke', protocol=2, command='printf sqlite-shell-ok', host_id=hid)
            for invalid in ('', 'bad', '0', '-1', str(hid + 65536), f'{hid},{hid}'):
                api('/task/store', dict(shell, host_id=invalid), expected=1)
            api('/task/store', dict(shell, spec='*/0 * * * * *'), expected=1)
            api('/task/store', dict(shell, spec='0 0 0 31 2 *'), expected=1)
            assert api('/task')['total'] == 0
            api('/task/store', shell)
            api('/task/store', dict(common, name='HTTP smoke', protocol=1, command=base + '/api/install/status'))
            tasks = api('/task')['data']
            assert len(tasks) == 2 and all(task['last_run'] is None for task in tasks)
            sid = next(task['id'] for task in tasks if task['protocol'] == 2)
            api(f'/host/remove/{hid}', {}, expected=1)
            missing = max(task['id'] for task in tasks) + 1
            for action in ('disable', 'enable', 'remove'):
                api(f'/task/{action}/{missing}', {}, expected=1)
            api(f'/task/run/{missing}', expected=1)

            # 禁用账号、只读权限、本人改密以及旧会话失效。
            api('/user/store', dict(name='reader', password='r', confirm_password='r', is_admin=0, status=0))
            login('reader', 'r', expected=1)
            reader = next(user for user in api('/user')['data'] if user['name'] == 'reader')
            assert reader['status'] == 0 and not reader['email']
            api(f"/user/enable/{reader['id']}", {})
            old = login('reader', 'r')['token']
            assert api('/task', auth=old)['total'] == 2
            check_overview(2, 2, auth=old)
            api(f'/task/disable/{sid}', {}, auth=old, expected=403)
            api(f'/task/run/{sid}', auth=old, expected=403)
            password = ' ' + '长密码' * 50 + ' '
            api('/user/editMyPassword', dict(old_password='r', new_password=password,
                                              confirm_new_password=password), auth=old)
            api('/task', auth=old, expected=401)
            login('reader', 'r', expected=1)
            login('reader', password.strip(), expected=1)
            new = login('reader', password)['token']
            api('/task', auth=new)
            api(f"/user/disable/{reader['id']}", {})
            api('/task', auth=new, expected=401)

            for task in tasks:
                api(f"/task/run/{task['id']}")

            def complete():
                logs = api('/task/log')['data']
                return logs if len(logs) == 2 and all(log['status'] == 2 for log in logs) else None

            logs = wait_for(complete, 'HTTP or shell execution failed')
            assert any('sqlite-shell-ok' in log['result'] for log in logs)
            assert any(log['protocol'] == 1 and json.loads(log['result'])['data'] is True for log in logs)
            check_overview(2, 2, logs)
            check_last_runs(logs)

            # 等到节点实际启动命令再发停止请求，核对日志状态和进程退出。
            api('/task/store', dict(shell, id=sid, command='echo $$ > started.pid; exec sleep 8', timeout=12))
            api(f'/task/run/{sid}')
            marker = data_dir / 'started.pid'
            wait_for(lambda: marker.exists() and marker.stat().st_size, 'shell did not start')
            pid = int(marker.read_text())
            assert not exited(pid)
            log = api(f'/task/log?task_id={sid}')['data'][0]
            assert log['status'] == 1
            check_last_runs(api('/task/log')['data'])
            api('/task/log/stop', dict(task_id=missing, id=log['id']), expected=1)
            api('/task/log/stop', dict(task_id=sid, id=log['id']))
            wait_for(lambda: exited(pid), 'shell still running after stop', timeout=3)
            wait_for(lambda: api(f'/task/log?task_id={sid}')['data'][0]['status'] == 3,
                     'cancelled shell missing from logs')
            api('/task/log/stop', dict(task_id=sid, id=log['id']), expected=1)
            logs = api('/task/log')['data']
            assert len(logs) == 3 and logs[0]['id'] == log['id'] and logs[0]['status'] == 3
            check_overview(2, 2, logs)
            check_last_runs(logs)

            # 运行失败的任务，核对今日失败次数以及列表的最近一次执行结果。
            api('/task/store', dict(shell, id=sid, command='exit 7'))
            api(f'/task/run/{sid}')
            wait_for(lambda: api(f'/task/log?task_id={sid}')['data'][0]['status'] == 0,
                     'failed shell missing from logs')
            logs = api('/task/log')['data']
            assert len(logs) == 4
            check_overview(2, 2, logs)
            check_last_runs(logs)

            # 不连接外部 SMTP 服务，只验证配置和重启后的密码保留情况。
            mail = dict(host='smtp.example.test', port=465, user='test@example.com', template='mail')
            api('/system/mail/update', mail, expected=1)
            api('/system/mail/update', dict(mail, port=65536, password='smtp-test-only'), expected=1)
            api('/system/mail/update', dict(mail, password='smtp-test-only'))
            stored = api('/system/mail')
            assert stored['password_set'] and 'password' not in stored
            api('/system/mail/update', dict(mail, template='edited'))
            api('/system/mail/update', dict(mail, host='changed.example.test'), expected=1)
            assert api('/system/mail')['template'] == 'edited'
            api('/system/webhook/update', dict(url='http://127.0.0.1:1', template='test-template'))
            assert api('/system/webhook')['template'] == 'test-template'
            for task in tasks:
                api(f"/task/disable/{task['id']}", {})
            stop(web)
            web = start_web()
            assert api('/install/status') is True
            check_overview(2, 0, logs)
            login('tester', 'wrong', expected=1)
            signed_in = login('tester', 'x')
            assert signed_in['uid'] == session['uid'] and signed_in['is_admin'] == 1
            token = signed_in['token']
            saved = api('/task')['data']
            assert len(saved) == 2 and all(task['status'] == 0 for task in saved)
            assert api('/task/log')['data'] == logs
            check_last_runs(logs)
            assert api('/system/webhook')['template'] == 'test-template'
            # 由调度器按时间触发一次 HTTP 任务，再停用并确认其不再排程。
            timed = dict(common, name='Scheduled smoke', protocol=1, spec='@every 1s',
                         command=base + '/api/install/status')
            api('/task/store', timed)
            scheduled = api('/task?name=Scheduled')['data'][0]
            tid = scheduled['id']
            assert not scheduled['next_run_time'].startswith('0001')
            wait_for(lambda: any(item['status'] == 2 for item in api(f'/task/log?task_id={tid}')['data']),
                     'scheduled HTTP job did not run')
            api(f'/task/disable/{tid}', {})
            assert api(f'/task?id={tid}')['data'][0]['next_run_time'].startswith('0001')
            api(f'/task/remove/{tid}', {})
            assert api('/task')['total'] == 2
            db = sqlite3.connect(data_dir / 'data/gocron.db')
            try:
                config = db.execute("SELECT value FROM setting WHERE code='mail' AND key='server'").fetchone()
                assert json.loads(config[0])['password'] == 'smtp-test-only'
                assert db.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
                assert db.execute('PRAGMA journal_mode').fetchone()[0] == 'wal'
            finally:
                db.close()
        finally:
            try:
                if web:
                    stop(web)
            finally:
                stop(node)
            output.seek(0)
            assert 'DATA RACE' not in output.read(), 'Go race detector reported a data race'
    print('PASS: embedded UI, two-field SQLite install, auto-login and permissions, schedule preview, '
          'task overview and latest runs, task validation, HTTP and shell '
          'execution, scheduled trigger, shell cancellation, logs, settings, restart persistence, SQLite integrity and WAL')
