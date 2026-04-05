Как запустить проект?
# Перейти в корень проекта
cd /PATH/devopstz
# Запустить docker-compose 
docker compose up --build

как проверить результат?
# Отправить запрос на localhost любым удобным способом
curl http://localhost

кратко — как работает схема (nginx → backend)
# nginx принимает все запросы на localhost на 80 порту
# Согласно нашей конфигурации все запросы без указания pattern проксируются в backend контейнер на порт 8080
# Backend отвечает текстом "Hello from Effective Mobile!" 
# nginx принимает ответ от backend и передает ответ пользователю отправившему запрос
[User] --> [Nginx:80] --> [Backend:8080]
