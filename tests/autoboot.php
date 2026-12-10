<?php

use Bootgly\ACI\Tests\Suites;

// Treino test registry — run with `bootgly test` from projects/Treino.
return new Suites(
   directories: [
      'tests/project/',
      'tests/services/',
   ]
);
