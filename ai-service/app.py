import os

from fastapi import FastAPI, Response
from fastapi.exceptions import RequestValidationError
from pydantic import BaseModel, ConfigDict, Field

from gigachat import BasketSelection, GigaChat, Intent

app = FastAPI(docs_url=None, redoc_url=None, openapi_url=None)
provider = GigaChat(os.getenv("GIGACHAT_AUTH_KEY", ""), os.getenv("GIGACHAT_SCOPE", "GIGACHAT_API_PERS"))


class Passage(BaseModel):
    model_config = ConfigDict(extra="forbid")
    text: str = Field(min_length=1, max_length=500)


class ClassifyRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")
    text: str = Field(min_length=1, max_length=600, pattern=r"^[а-яё]+( [а-яё]+)*$")
    passages: list[Passage] = Field(default_factory=list, max_length=32)


class BasketService(BaseModel):
    model_config = ConfigDict(extra="forbid")
    code: str = Field(min_length=1, max_length=64, pattern=r"^[a-z][a-z0-9_]*$")
    name: str = Field(min_length=1, max_length=120)


class BasketRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")
    text: str = Field(min_length=1, max_length=1600, pattern=r"^(?:[а-яё]+|q[1-9][0-9]*|[,.;!?:])(?: (?:[а-яё]+|q[1-9][0-9]*|[,.;!?:]))*$")
    services: list[BasketService] = Field(min_length=1, max_length=32)
    quantity_count: int = Field(ge=1, le=12)


@app.exception_handler(RequestValidationError)
async def invalid_request(_request, _error):
    return Response(status_code=422)


@app.post("/classify", response_model=Intent)
def classify(request: ClassifyRequest):
    result = provider.classify(request.text, [item.text for item in request.passages])
    return result if result is not None else Response(status_code=503)


@app.post("/classify-basket", response_model=BasketSelection)
def classify_basket(request: BasketRequest):
    result = provider.classify(request.text, basket={
        "question": request.text,
        "services": {index: service.model_dump() for index, service in enumerate(request.services, 1)},
        "quantity_count": request.quantity_count,
    })
    return result if result is not None else Response(status_code=503)
