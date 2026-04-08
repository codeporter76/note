import requests
import json
import io
import base64
from PIL import Image

# 本地图片路径
image_path = "/Users/zz/Downloads/ima_e3a2f34.jpeg"

# 目标请求URL
url = "http://0.0.0.0:9010/infer"

# 打开图片文件，以二进制方式读取
with open(image_path, "rb") as f:
    # 构造files参数，键一般服务器端接口要求定义
    img_bytes = f.read()

img_base64_str = base64.b64encode(img_bytes).decode('utf-8')
# print(img_base64_str)
ctc = {
    "id":"123",
    "data": img_base64_str
    }  # 假设接口接收参数名是file
# 发送POST请求
response = requests.post(url, json=ctc)
if response.status_code == 500:
    print(response.content)

content = json.loads(response.text)
img_bytes = base64.b64decode(content['predictions'])
image = Image.open(io.BytesIO(img_bytes))
image.save("/Users/zz/Desktop/note/pycode/image.png")
# 打印响应内容
print(response.status_code)
print(response.text)















