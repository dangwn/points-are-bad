kubectl apply -f ./namespace
sleep 1

kubectl apply -f ./postgres
kubectl apply -f ./adminer
kubectl apply -f ./redis
kubectl apply -f ./rabbitmq
sleep 3

kubectl apply -f ./jobs/db-migrations
kubectl apply -f ./jobs/create-rmq-queues
sleep 5

kubectl apply -f ./services/email-server
kubectl apply -f ./services/auth-server
kubectl apply -f ./services/pab-server
kubectl apply -f ./services/mailbox
sleep 5

kubectl apply -f ./nginx
sleep 1

kubectl apply -f ./jobs/create-admin-user
sleep 1
