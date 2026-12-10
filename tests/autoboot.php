<?php

use Bootgly\ACI\Tests\Suites;

// Fôlego test registry — run with `bootgly test` from projects/Folego.
return new Suites(
   directories: [
      'tests/project/',
      'tests/services/',
   ]
);
