from flask import Flask, jsonify
import psutil

app = Flask(__name__)

@app.route('/metrics')
def metrics():
    cpu_percent = psutil.cpu_percent(interval=0.5)
    memory = psutil.virtual_memory()._asdict()
    disk = psutil.disk_usage('/')._asdict()
    net = psutil.net_io_counters()._asdict()
    return jsonify({
        'cpu_percent': cpu_percent,
        'memory': memory,
        'disk': disk,
        'net_io': net
    })

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=8080)
