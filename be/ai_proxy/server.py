import logging
import signal
import sys
import time
from concurrent import futures

import grpc

from proto.ai_service_pb2 import DiagramResponse
import proto.ai_service_pb2_grpc as ai_service_pb2_grpc
from config.settings import config
from app.services.service import AIService
from utils.logger import set_user_id, clear_user_id, set_request_id, clear_request_id, get_logger, delete_log_files

logger = get_logger(__name__)


class DiagramGeneratorServicer(ai_service_pb2_grpc.DiagramGeneratorServicer):
    def __init__(self):
        self.ai_service = AIService()

    def ProcessPrompt(self, request, context):
        try:
            metadata = dict(context.invocation_metadata())
            request_id = metadata.get("x-request-id", "unknown")
            user_id = metadata.get("x-user-id", "unknown")

            set_user_id(user_id)
            set_request_id(request_id)

            logger.log_with_extra(
                logging.INFO,
                f"Received prompt request",
                extra_data={"prompt_preview": request.prompt[:50] + "...", "prompt_length": len(request.prompt)},
            )

            result = self.ai_service.process_prompt(request.prompt)

            clear_user_id()
            clear_request_id()
            return DiagramResponse(description=result.description, mermaid_diagram=result.mermaid_diagram)
        except Exception as e:
            error_msg = str(e)
            logger.error(f"Error processing prompt: {error_msg}")
            context.set_code(grpc.StatusCode.INTERNAL)
            context.set_details(f"Error processing prompt: {error_msg}")
            clear_user_id()
            clear_request_id()
            return DiagramResponse()


def serve():
    try:
        server_port = config.get_server_config().get("port")
        server = grpc.server(futures.ThreadPoolExecutor(max_workers=2))
        ai_service_pb2_grpc.add_DiagramGeneratorServicer_to_server(DiagramGeneratorServicer(), server)

        server.add_insecure_port(f"[::]:{server_port}")
        server.start()

        logger.info(f"Server started on port {server_port}")

        def handle_signal(signum, frame):
            logger.info("Received shutdown signal, stopping server...")
            server.stop(grace=5)
            logger.info("Server stopped")
            delete_log_files()
            sys.exit(0)

        signal.signal(signal.SIGINT, handle_signal)
        signal.signal(signal.SIGTERM, handle_signal)

        try:
            while True:
                time.sleep(86400)
        except KeyboardInterrupt:
            server.stop(grace=5)
            logger.info("Server stopped")
            delete_log_files()

    except Exception as e:
        logger.error(f"Failed to start server: {str(e)}")
        delete_log_files()
        sys.exit(1)


if __name__ == "__main__":
    serve()
