from torchvision.transforms import Compose, RandomCrop, ToTensor, ToPILImage, Resize, RandomHorizontalFlip
from PIL import Image
from torch.utils.data import default_collate



def ImageTransform(loadSize):
    return Compose([
        Resize(size=loadSize, interpolation=Image.BICUBIC),
        ToTensor(),
    ])

img = Image.open("/Users/zz/Downloads/ima_e3a2f34.jpeg")

cvt = ImageTransform([512,512])
x = cvt(img.convert('RGB'))
x = default_collate([(x)])
print(x)
