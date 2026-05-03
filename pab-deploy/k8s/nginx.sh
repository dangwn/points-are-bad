kubectl delete svc -n pab nginx-service
kubectl delete deploy -n pab nginx-deployment
kubectl delete ingress -n pab nginx-ingress
kubectl delete cm -n pab nginx-config

kubectl apply -f ./nginx
