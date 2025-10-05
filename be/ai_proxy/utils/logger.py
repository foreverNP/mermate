import json
import logging
import sys
import traceback
import threading
import contextvars
from logging.handlers import RotatingFileHandler
import os


current_user_id = contextvars.ContextVar("user_id", default=None)
current_request_id = contextvars.ContextVar("request_id", default=None)

LOG_DIR = "/var/log/ai_service/"
LOG_FILE = os.path.join(LOG_DIR, "app.log")
MAX_LOG_SIZE = 100 * 1024 * 1024
BACKUP_COUNT = 1

os.makedirs(LOG_DIR, exist_ok=True)


def set_user_id(user_id):
    current_user_id.set(user_id)


def set_request_id(request_id):
    current_request_id.set(request_id)


def clear_user_id():
    current_user_id.set(None)


def clear_request_id():
    current_request_id.set(None)


def get_user_id():
    return current_user_id.get()


def get_request_id():
    return current_request_id.get()


class JsonLogFormatter(logging.Formatter):
    def format(self, record):
        data = {
            "timestamp": record.created,
            "level": record.levelname,
            "message": record.getMessage(),
            "thread": threading.current_thread().name,
            "path": record.pathname,
        }

        user_id = current_user_id.get()
        if user_id is not None:
            data["user_id"] = user_id

        request_id = current_request_id.get()
        if request_id is not None:
            data["request_id"] = request_id

        if record.exc_info:
            data["traceback"] = traceback.format_exception(*record.exc_info)

        if hasattr(record, "extra_data"):
            data.update(record.extra_data)

        return json.dumps(data, ensure_ascii=False)


class CustomLogger(logging.Logger):
    def log_with_extra(self, level, msg, *args, **kwargs):
        extra_data = kwargs.pop("extra_data", {})
        extra = kwargs.pop("extra", {}) or {}

        if not extra:
            extra = {}

        extra["extra_data"] = extra_data

        self.log(level, msg, *args, extra=extra, **kwargs)


logging.setLoggerClass(CustomLogger)

console_handler = logging.StreamHandler(sys.stdout)
console_handler.setFormatter(JsonLogFormatter())

file_handler = RotatingFileHandler(LOG_FILE, maxBytes=MAX_LOG_SIZE, backupCount=BACKUP_COUNT, encoding="utf-8")
file_handler.setFormatter(JsonLogFormatter())


logging.basicConfig(level=logging.DEBUG, handlers=[console_handler, file_handler])


def get_logger(name):
    return logging.getLogger(name)


def delete_log_files():
    try:
        if os.path.exists(LOG_FILE):
            os.remove(LOG_FILE)
        for i in range(1, BACKUP_COUNT + 1):
            backup_file = f"{LOG_FILE}.{i}"
            if os.path.exists(backup_file):
                os.remove(backup_file)
        return True
    except Exception as e:
        print(f"Error deleting log files: {str(e)}")
        return False
