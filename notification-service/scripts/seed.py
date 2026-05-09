import grpc
import time
import random
import sys
import os

# To use this script, you need to compile the proto file to python:
# python -m grpc_tools.protoc -I../proto --python_out=. --grpc_python_out=. ../proto/notification.proto
try:
    import notification_pb2
    import notification_pb2_grpc
except ImportError:
    print("Please generate the Python gRPC stubs first.")
    print("Run: pip install grpcio grpcio-tools")
    print("Then: python -m grpc_tools.protoc -I../../proto --python_out=. --grpc_python_out=. ../../proto/notification.proto")
    sys.exit(1)

def run():
    # Connect to the local gRPC server
    channel = grpc.insecure_channel('localhost:50051')
    stub = notification_pb2_grpc.NotificationServiceStub(channel)

    user_id = "test-user-123"
    
    print(f"--- Seeding data for {user_id} ---")
    
    types = [
        notification_pb2.NOTIFICATION_TYPE_LIKE,
        notification_pb2.NOTIFICATION_TYPE_COMMENT,
        notification_pb2.NOTIFICATION_TYPE_FOLLOW,
        notification_pb2.NOTIFICATION_TYPE_MENTION,
        notification_pb2.NOTIFICATION_TYPE_SYSTEM
    ]
    
    titles = ["New Like", "New Comment", "New Follower", "You were mentioned", "System Update"]
    
    created_ids = []

    # 1. Send Notifications
    for i in range(5):
        t_idx = random.randint(0, 4)
        req = notification_pb2.SendNotificationRequest(
            user_id=user_id,
            sender_id=f"sender-{random.randint(1,100)}",
            type=types[t_idx],
            title=titles[t_idx],
            body=f"This is a test notification body {i}",
            reference_id=f"post-{random.randint(1000,9999)}"
        )
        try:
            resp = stub.SendNotification(req)
            print(f"Created Notification: {resp.notification.id}")
            created_ids.append(resp.notification.id)
            time.sleep(0.5)
        except grpc.RpcError as e:
            print(f"Error sending notification: {e.details()}")

    print("\n--- Listing Unread Count ---")
    try:
        count_req = notification_pb2.GetUnreadCountRequest(user_id=user_id)
        count_resp = stub.GetUnreadCount(count_req)
        print(f"Unread Count: {count_resp.count}")
    except grpc.RpcError as e:
        print(f"Error getting count: {e.details()}")

    print("\n--- Marking first notification as read ---")
    if created_ids:
        try:
            read_req = notification_pb2.MarkAsReadRequest(
                notification_id=created_ids[0],
                user_id=user_id
            )
            stub.MarkAsRead(read_req)
            print(f"Marked {created_ids[0]} as read.")
        except grpc.RpcError as e:
             print(f"Error marking read: {e.details()}")

    print("\n--- Listing Notifications (Page 1, limit 3) ---")
    try:
        list_req = notification_pb2.GetNotificationsRequest(
            user_id=user_id,
            page=1,
            per_page=3
        )
        list_resp = stub.GetNotifications(list_req)
        print(f"Total found: {list_resp.total}")
        for n in list_resp.notifications:
            print(f"- [{n.id}] {n.title} (Read: {n.is_read})")
    except grpc.RpcError as e:
        print(f"Error listing: {e.details()}")

if __name__ == '__main__':
    run()
