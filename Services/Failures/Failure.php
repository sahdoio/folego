<?php

namespace Treino\Services\Failures;


use RuntimeException;


/**
 * Base of every domain failure a Service throws — HTTP-agnostic; controllers translate it.
 */
abstract class Failure extends RuntimeException
{
}
